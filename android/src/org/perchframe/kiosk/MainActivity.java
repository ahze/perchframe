package org.perchframe.kiosk;

import android.annotation.SuppressLint;
import android.app.Activity;
import android.app.AlarmManager;
import android.app.AlertDialog;
import android.app.PendingIntent;
import android.content.BroadcastReceiver;
import android.content.Context;
import android.content.Intent;
import android.content.IntentFilter;
import android.content.SharedPreferences;
import android.content.pm.PackageInstaller;
import android.graphics.Bitmap;
import android.graphics.Color;
import android.graphics.PixelFormat;
import android.graphics.drawable.GradientDrawable;
import android.media.AudioManager;
import android.net.Uri;
import android.net.nsd.NsdManager;
import android.net.nsd.NsdServiceInfo;
import android.net.wifi.WifiManager;
import android.os.Build;
import android.os.Bundle;
import android.os.Handler;
import android.os.Looper;
import android.os.PowerManager;
import android.os.SystemClock;
import android.provider.Settings;
import android.text.InputType;
import android.view.Gravity;
import android.view.MotionEvent;
import android.view.View;
import android.view.WindowInsets;
import android.view.WindowInsetsController;
import android.view.WindowManager;
import android.webkit.CookieManager;
import android.webkit.JavascriptInterface;
import android.webkit.RenderProcessGoneDetail;
import android.webkit.SslErrorHandler;
import android.webkit.WebChromeClient;
import android.net.http.SslError;
import android.webkit.WebResourceError;
import android.webkit.WebResourceRequest;
import android.webkit.WebResourceResponse;
import android.webkit.WebSettings;
import android.webkit.WebView;
import android.webkit.WebViewClient;
import android.widget.EditText;
import android.widget.FrameLayout;
import android.widget.TextView;
import android.widget.Toast;
import java.io.BufferedReader;
import java.io.File;
import java.io.FileInputStream;
import java.io.FileOutputStream;
import java.io.InputStream;
import java.io.InputStreamReader;
import java.io.OutputStream;
import java.net.HttpURLConnection;
import java.net.Inet4Address;
import java.net.InetAddress;
import java.net.NetworkInterface;
import java.net.URL;
import java.security.MessageDigest;
import java.security.SecureRandom;
import java.security.cert.X509Certificate;
import java.util.ArrayList;
import java.util.Calendar;
import java.util.Enumeration;
import java.util.UUID;
import java.util.concurrent.atomic.AtomicBoolean;
import javax.net.ssl.HttpsURLConnection;
import javax.net.ssl.SSLContext;
import javax.net.ssl.TrustManager;
import javax.net.ssl.X509TrustManager;
import org.json.JSONArray;
import org.json.JSONObject;

public class MainActivity extends Activity {
    private static final String PREFS = "perchframe_kiosk";
    private static final String KEY_URL = "server_url";
    private static final String KEY_HIDE_GEAR = "hide_gear";
    private static final String KEY_DAY_BRIGHTNESS = "day_brightness";
    private static final String KEY_REAR_LIGHT = "rear_light";
    private static final String REAR_LIGHT_NODE = "/dev/kb_pwr";
    private static final String MDNS_TYPE = "_perchframe._tcp.";
    private static final String ACTION_NIGHT_HEARTBEAT = "org.perchframe.kiosk.NIGHT_HEARTBEAT";
    private static final long NIGHT_ALARM_INTERVAL_MS = 120_000L;

    private FrameLayout rootLayout;
    private WebView webView;
    private TextView reconnectView;
    private TextView gearBtn;
    private View returnOverlay;
    private final Handler handler = new Handler(Looper.getMainLooper());
    private volatile boolean hasLoadError = false;
    private volatile boolean hasLoadedInitialPage = false;
    private volatile boolean nightScreenOff = false;
    private int reconnectDelayMs = 4000;
    private int consecutiveLoadErrors = 0;
    private boolean silentMdnsActive = false;
    private long lastSilentMdnsMs = 0L;
    private boolean receiversRegistered = false;
    private final BroadcastReceiver nightAlarmReceiver = new BroadcastReceiver() {
        @Override
        public void onReceive(Context context, Intent intent) {
            if (nightScreenOff) {
                tickNightHeartbeat();
            }
        }
    };
    private final BroadcastReceiver screenOnReceiver = new BroadcastReceiver() {
        @Override
        public void onReceive(Context context, Intent intent) {
            if (Intent.ACTION_SCREEN_ON.equals(intent != null ? intent.getAction() : null) && nightScreenOff) {
                runOnUiThread(() -> {
                    wakeScreenOnUI();
                    if (webView != null) {
                        try {
                            webView.resumeTimers();
                            webView.evaluateJavascript(
                                "window.__perchframeNativeWake && window.__perchframeNativeWake()",
                                null
                            );
                        } catch (Exception ignored) {
                        }
                    }
                });
            }
        }
    };
    private final Runnable silentMdnsStopRunnable = () -> {
        if (silentMdnsActive) {
            stopMdnsDiscovery();
        }
    };
    private final Runnable reconnectRunnable = () -> {
        String u = getSavedUrl();
        if (u != null && !u.isEmpty() && webView != null) {
            webView.loadUrl(u);
        }
    };
    private final Runnable loadTimeoutRunnable = () -> {
        if (!hasLoadedInitialPage && reconnectView != null) {
            String origin = getSavedOrigin();
            String detail = (origin != null && !origin.isEmpty()) ? ("\n" + origin) : "";
            reconnectView.setText(
                "Still trying to reach PerchFrame..." + detail
                    + "\nFrame Wi-Fi: " + getDeviceIP()
                    + "\n\nCheck that your PerchFrame server is running and reachable from this Wi-Fi network."
                    + "\nTap anywhere for Wi-Fi & Server Settings"
            );
            reconnectView.setVisibility(View.VISIBLE);
        }
    };
    private final Runnable nightHeartbeatRunnable = this::tickNightHeartbeat;

    private void tickNightHeartbeat() {
        if (nightScreenOff) {
            // Renew the 16-hour partial wake lock lease on every heartbeat so >16h sleeps never expire.
            acquireNightWakeLock();
        }
        if (webView != null) {
            try {
                webView.resumeTimers();
                webView.evaluateJavascript(
                    "window.__perchframeNativeTick && window.__perchframeNativeTick()",
                    null
                );
            } catch (Exception ignored) {
            }
        }
        if (nightScreenOff) {
            handler.removeCallbacks(nightHeartbeatRunnable);
            handler.postDelayed(nightHeartbeatRunnable, 30000L);
            scheduleNightAlarm();
        }
    }
    private int cornerTaps = 0;
    private long lastCornerTapMs = 0;

    private NsdManager nsdManager;
    private DiscoveryListenerImpl discoveryListener;
    private AlertDialog discoveryDialog;
    private final AtomicBoolean resolvingMdns = new AtomicBoolean(false);
    private PowerManager.WakeLock nightPollWakeLock;
    private WifiManager.WifiLock nightWifiLock;
    private WifiManager.MulticastLock mdnsMulticastLock;
    private String pendingUpdateUrl = null;
    private String pendingUpdateTag = null;
    private String pendingUpdateSha256 = null;
    private volatile String activeInstallToken = null;

    private static class KioskWebView extends WebView {
        private final MainActivity act;

        KioskWebView(MainActivity act) {
            super(act);
            this.act = act;
        }

        @Override
        protected void onWindowVisibilityChanged(int visibility) {
            // Keep Chromium JS timers and EventSource alive while the physical backlight is off overnight.
            if (act.nightScreenOff && visibility != View.VISIBLE) {
                super.onWindowVisibilityChanged(View.VISIBLE);
                return;
            }
            super.onWindowVisibilityChanged(visibility);
        }
    }

    @SuppressLint("SetJavaScriptEnabled")
    private WebView buildConfiguredWebView() {
        WebView wv = new KioskWebView(this);
        wv.setBackgroundColor(0xFF0C0F10);
        WebSettings ws = wv.getSettings();
        ws.setJavaScriptEnabled(true);
        ws.setDomStorageEnabled(true);
        ws.setAllowFileAccess(false);
        ws.setAllowContentAccess(false);
        ws.setAllowFileAccessFromFileURLs(false);
        ws.setAllowUniversalAccessFromFileURLs(false);
        ws.setGeolocationEnabled(false);
        ws.setSaveFormData(false);
        ws.setMediaPlaybackRequiresUserGesture(false);
        ws.setUseWideViewPort(true);
        ws.setLoadWithOverviewMode(true);
        ws.setCacheMode(WebSettings.LOAD_DEFAULT);

        wv.addJavascriptInterface(new NativeBridge(this), "PerchFrameNative");
        wv.setWebChromeClient(new WebChromeClient());
        wv.setWebViewClient(new KioskWebViewClient(this));
        return wv;
    }

    private void recreateWebViewAfterCrash() {
        if (isFinishing() || isDestroyed() || rootLayout == null) return;
        if (webView != null) {
            try {
                rootLayout.removeView(webView);
                webView.removeJavascriptInterface("PerchFrameNative");
                webView.destroy();
            } catch (Exception ignored) {
            }
            webView = null;
        }
        webView = buildConfiguredWebView();
        rootLayout.addView(webView, 0, new FrameLayout.LayoutParams(
            FrameLayout.LayoutParams.MATCH_PARENT,
            FrameLayout.LayoutParams.MATCH_PARENT
        ));
        String url = getSavedUrl();
        if (url != null && !url.isEmpty()) {
            loadTargetUrl(url);
        }
    }

    private void flushCookiesSafe() {
        try {
            CookieManager cm = CookieManager.getInstance();
            if (cm != null) {
                cm.flush();
            }
        } catch (Exception ignored) {
        }
    }

    private void loadTargetUrl(final String url) {
        if (url == null || url.isEmpty() || webView == null) return;
        hasLoadError = false;
        hasLoadedInitialPage = false;
        reconnectDelayMs = 4000;
        consecutiveLoadErrors = 0;
        handler.removeCallbacks(reconnectRunnable);
        handler.removeCallbacks(loadTimeoutRunnable);
        if (reconnectView != null) {
            String origin = getSavedOrigin();
            String detail = (origin != null && !origin.isEmpty()) ? ("\n" + origin) : "";
            reconnectView.setText(
                "Connecting to PerchFrame..." + detail
                    + "\nFrame Wi-Fi: " + getDeviceIP()
                    + "\n\nTap anywhere for Wi-Fi & Server Settings"
            );
            reconnectView.setVisibility(View.VISIBLE);
        }
        handler.postDelayed(loadTimeoutRunnable, 12000L);
        webView.loadUrl(url);
    }

    @SuppressLint("SetJavaScriptEnabled")
    @Override
    protected void onCreate(Bundle savedInstanceState) {
        super.onCreate(savedInstanceState);
        getWindow().addFlags(WindowManager.LayoutParams.FLAG_KEEP_SCREEN_ON);
        try {
            if (Settings.System.canWrite(this)) {
                Settings.System.putInt(getContentResolver(), Settings.System.SCREEN_OFF_TIMEOUT, 2147483647);
                int dayBrt = getSavedDayBrightness();
                Settings.System.putInt(getContentResolver(), Settings.System.SCREEN_BRIGHTNESS, dayBrt);
            }
        } catch (Exception ignored) {
        }
        if (hasRearLight()) {
            writeRearLight(getSavedRearLight());
        }

        webView = buildConfiguredWebView();

        FrameLayout root = new FrameLayout(this);
        rootLayout = root;
        root.setBackgroundColor(0xFF0C0F10);
        root.addView(webView, new FrameLayout.LayoutParams(
            FrameLayout.LayoutParams.MATCH_PARENT,
            FrameLayout.LayoutParams.MATCH_PARENT
        ));

        reconnectView = new TextView(this);
        reconnectView.setBackgroundColor(0xFF080C0B);
        reconnectView.setTextColor(0xFFB4C6BE);
        reconnectView.setTextSize(16f);
        reconnectView.setPadding(48, 32, 48, 32);
        reconnectView.setGravity(Gravity.CENTER);
        reconnectView.setText("Connecting to PerchFrame...");
        reconnectView.setOnClickListener(v -> showDeviceSettingsMenu());
        reconnectView.setVisibility(View.GONE);
        root.addView(reconnectView, new FrameLayout.LayoutParams(
            FrameLayout.LayoutParams.MATCH_PARENT,
            FrameLayout.LayoutParams.MATCH_PARENT
        ));

        gearBtn = new TextView(this);
        gearBtn.setText("\u2699");
        gearBtn.setTextSize(20);
        gearBtn.setTextColor(0x88FFFFFF);
        gearBtn.setGravity(Gravity.CENTER);
        gearBtn.setPadding(14, 10, 14, 10);
        gearBtn.setOnClickListener(v -> showDeviceSettingsMenu());
        FrameLayout.LayoutParams glp = new FrameLayout.LayoutParams(
            FrameLayout.LayoutParams.WRAP_CONTENT,
            FrameLayout.LayoutParams.WRAP_CONTENT,
            Gravity.TOP | Gravity.START
        );
        glp.setMargins(8, 8, 0, 0);
        root.addView(gearBtn, glp);
        updateGearVisibility();

        setContentView(root);
        applyImmersiveMode();
        registerKioskReceivers();
        handleIntentUrl(getIntent());

        String url = getSavedUrl();
        if (url == null || url.isEmpty()) {
            startMdnsDiscovery(true);
        } else {
            loadTargetUrl(url);
        }
    }

    @Override
    protected void onPause() {
        flushCookiesSafe();
        super.onPause();
    }

    @Override
    protected void onResume() {
        super.onResume();
        hideReturnOverlay();
        applyImmersiveMode();
        if (pendingUpdateUrl != null && Build.VERSION.SDK_INT >= 26 && getPackageManager().canRequestPackageInstalls()) {
            String url = pendingUpdateUrl;
            String tag = pendingUpdateTag != null ? pendingUpdateTag : "update";
            String sha = pendingUpdateSha256;
            pendingUpdateUrl = null;
            pendingUpdateTag = null;
            pendingUpdateSha256 = null;
            startApkDownload(tag, url, sha);
            return;
        }
        String saved = getSavedUrl();
        if ((saved == null || saved.isEmpty()) && discoveryDialog == null) {
            startMdnsDiscovery(true);
        } else if (saved != null && !saved.isEmpty() && (hasLoadError || !hasLoadedInitialPage)) {
            loadTargetUrl(saved);
        }
    }

    @Override
    protected void onDestroy() {
        handler.removeCallbacks(reconnectRunnable);
        handler.removeCallbacks(loadTimeoutRunnable);
        handler.removeCallbacks(nightHeartbeatRunnable);
        handler.removeCallbacks(silentMdnsStopRunnable);
        cancelNightAlarm();
        unregisterKioskReceivers();
        flushCookiesSafe();
        releaseNightWakeLock();
        hideReturnOverlay();
        stopMdnsDiscovery();
        if (webView != null) {
            try {
                webView.stopLoading();
                webView.removeJavascriptInterface("PerchFrameNative");
                webView.destroy();
            } catch (Exception ignored) {
            }
            webView = null;
        }
        super.onDestroy();
    }

    @SuppressWarnings("deprecation")
    private void acquireNightWakeLock() {
        try {
            if (nightPollWakeLock == null) {
                PowerManager pm = (PowerManager) getSystemService(Context.POWER_SERVICE);
                if (pm != null) {
                    nightPollWakeLock = pm.newWakeLock(PowerManager.PARTIAL_WAKE_LOCK, "perchframe:night_poll");
                    nightPollWakeLock.setReferenceCounted(false);
                }
            }
            if (nightPollWakeLock != null) {
                // Renew 16-hour ceiling on each heartbeat; released automatically on screenOn() / onDestroy().
                nightPollWakeLock.acquire(16L * 60L * 60L * 1000L);
            }
            if (nightWifiLock == null || !nightWifiLock.isHeld()) {
                WifiManager wm = (WifiManager) getApplicationContext().getSystemService(Context.WIFI_SERVICE);
                if (wm != null) {
                    // WIFI_MODE_FULL_LOW_LATENCY is ignored by Android 10+ as soon as the screen turns off;
                    // WIFI_MODE_FULL_HIGH_PERF stays active while the screen is off so remote Wake stays reachable.
                    nightWifiLock = wm.createWifiLock(WifiManager.WIFI_MODE_FULL_HIGH_PERF, "perchframe:night_wifi");
                    nightWifiLock.setReferenceCounted(false);
                    nightWifiLock.acquire();
                }
            }
        } catch (Exception ignored) {
        }
    }

    private PendingIntent getNightAlarmPendingIntent() {
        Intent i = new Intent(ACTION_NIGHT_HEARTBEAT).setPackage(getPackageName());
        int flags = PendingIntent.FLAG_UPDATE_CURRENT;
        if (Build.VERSION.SDK_INT >= 23) {
            flags |= PendingIntent.FLAG_IMMUTABLE;
        }
        return PendingIntent.getBroadcast(this, 4102, i, flags);
    }

    private void scheduleNightAlarm() {
        try {
            AlarmManager am = (AlarmManager) getSystemService(Context.ALARM_SERVICE);
            if (am == null) return;
            long triggerAt = SystemClock.elapsedRealtime() + NIGHT_ALARM_INTERVAL_MS;
            PendingIntent pi = getNightAlarmPendingIntent();
            if (Build.VERSION.SDK_INT >= 23) {
                am.setAndAllowWhileIdle(AlarmManager.ELAPSED_REALTIME_WAKEUP, triggerAt, pi);
            } else {
                am.set(AlarmManager.ELAPSED_REALTIME_WAKEUP, triggerAt, pi);
            }
        } catch (Exception ignored) {
        }
    }

    private void cancelNightAlarm() {
        try {
            AlarmManager am = (AlarmManager) getSystemService(Context.ALARM_SERVICE);
            if (am != null) {
                am.cancel(getNightAlarmPendingIntent());
            }
        } catch (Exception ignored) {
        }
    }

    @SuppressLint("UnspecifiedRegisterReceiverFlag")
    private void registerKioskReceivers() {
        if (receiversRegistered) return;
        try {
            IntentFilter nightFilter = new IntentFilter(ACTION_NIGHT_HEARTBEAT);
            IntentFilter screenFilter = new IntentFilter(Intent.ACTION_SCREEN_ON);
            if (Build.VERSION.SDK_INT >= 33) {
                registerReceiver(nightAlarmReceiver, nightFilter, Context.RECEIVER_NOT_EXPORTED);
                registerReceiver(screenOnReceiver, screenFilter, Context.RECEIVER_EXPORTED);
            } else {
                registerReceiver(nightAlarmReceiver, nightFilter);
                registerReceiver(screenOnReceiver, screenFilter);
            }
            receiversRegistered = true;
        } catch (Exception ignored) {
        }
    }

    private void unregisterKioskReceivers() {
        if (!receiversRegistered) return;
        receiversRegistered = false;
        try {
            unregisterReceiver(nightAlarmReceiver);
        } catch (Exception ignored) {
        }
        try {
            unregisterReceiver(screenOnReceiver);
        } catch (Exception ignored) {
        }
    }

    private void releaseNightWakeLock() {
        try {
            if (nightPollWakeLock != null && nightPollWakeLock.isHeld()) {
                nightPollWakeLock.release();
            }
        } catch (Exception ignored) {
        }
        try {
            if (nightWifiLock != null && nightWifiLock.isHeld()) {
                nightWifiLock.release();
            }
        } catch (Exception ignored) {
        }
    }

    private void acquireMulticastLock() {
        try {
            if (mdnsMulticastLock != null && mdnsMulticastLock.isHeld()) return;
            WifiManager wm = (WifiManager) getApplicationContext().getSystemService(Context.WIFI_SERVICE);
            if (wm != null) {
                mdnsMulticastLock = wm.createMulticastLock("perchframe:mdns");
                mdnsMulticastLock.setReferenceCounted(false);
                mdnsMulticastLock.acquire();
            }
        } catch (Exception ignored) {
        }
    }

    private void releaseMulticastLock() {
        try {
            if (mdnsMulticastLock != null && mdnsMulticastLock.isHeld()) {
                mdnsMulticastLock.release();
            }
        } catch (Exception ignored) {
        }
    }

    @Override
    protected void onNewIntent(Intent intent) {
        super.onNewIntent(intent);
        setIntent(intent);
        if (intent != null && intent.hasExtra(PackageInstaller.EXTRA_STATUS)) {
            String expectedToken = activeInstallToken;
            String gotToken = intent.getStringExtra("pf_install_token");
            if (expectedToken == null || !expectedToken.equals(gotToken)) {
                return;
            }
            int status = intent.getIntExtra(PackageInstaller.EXTRA_STATUS, PackageInstaller.STATUS_FAILURE);
            if (status == PackageInstaller.STATUS_PENDING_USER_ACTION) {
                Intent confirm = intent.getParcelableExtra(Intent.EXTRA_INTENT);
                if (confirm != null) {
                    confirm.removeFlags(
                        Intent.FLAG_GRANT_READ_URI_PERMISSION
                            | Intent.FLAG_GRANT_WRITE_URI_PERMISSION
                            | Intent.FLAG_GRANT_PERSISTABLE_URI_PERMISSION
                            | Intent.FLAG_GRANT_PREFIX_URI_PERMISSION
                    );
                    startActivity(confirm);
                }
                return;
            }
            activeInstallToken = null;
            if (status == PackageInstaller.STATUS_SUCCESS) {
                Toast.makeText(this, "PerchFrame updated", Toast.LENGTH_SHORT).show();
                return;
            } else if (status != PackageInstaller.STATUS_FAILURE_ABORTED) {
                String msg = intent.getStringExtra(PackageInstaller.EXTRA_STATUS_MESSAGE);
                Toast.makeText(this, "Update failed" + (msg != null ? ": " + msg : ""), Toast.LENGTH_LONG).show();
                return;
            }
        }
        if (handleIntentUrl(intent)) {
            stopMdnsDiscovery();
            if (discoveryDialog != null) {
                try {
                    discoveryDialog.dismiss();
                } catch (Exception ignored) {
                }
                discoveryDialog = null;
            }
            String url = getSavedUrl();
            if (url != null && !url.isEmpty()) {
                loadTargetUrl(url);
            }
        }
    }

    private boolean handleIntentUrl(Intent intent) {
        if (intent == null) return false;
        String extra = intent.getStringExtra("url");
        if (extra == null || extra.trim().isEmpty()) return false;
        // Only accept unprompted intent URLs when no server is configured yet (prevents third-party app hijack).
        String existing = getSavedUrl();
        if (existing != null && !existing.isEmpty()) return false;
        String candidate = extra.trim();
        if (!candidate.startsWith("http://") && !candidate.startsWith("https://")) return false;
        saveUrl(withFrameParam(candidate));
        return true;
    }

    private String getSavedOrigin() {
        String saved = getSavedUrl();
        if (saved == null || saved.isEmpty()) return "";
        try {
            Uri s = Uri.parse(saved);
            String scheme = s.getScheme();
            String host = s.getHost();
            if (scheme == null || host == null || host.isEmpty()) return "";
            int port = s.getPort();
            if (port != -1) {
                return scheme.toLowerCase() + "://" + host + ":" + port;
            }
            return scheme.toLowerCase() + "://" + host;
        } catch (Exception ignored) {
            return "";
        }
    }

    private boolean isSameOriginAsSaved(String targetUrl) {
        if (targetUrl == null || targetUrl.isEmpty()) return false;
        String saved = getSavedUrl();
        if (saved == null || saved.isEmpty()) return false;
        try {
            Uri s = Uri.parse(saved);
            Uri t = Uri.parse(targetUrl);
            if (s.getScheme() == null || t.getScheme() == null) return false;
            if (!s.getScheme().equalsIgnoreCase(t.getScheme())) return false;
            if (s.getHost() == null || t.getHost() == null) return false;
            if (!s.getHost().equalsIgnoreCase(t.getHost())) return false;
            int sp = s.getPort() != -1 ? s.getPort() : ("https".equalsIgnoreCase(s.getScheme()) ? 443 : 80);
            int tp = t.getPort() != -1 ? t.getPort() : ("https".equalsIgnoreCase(t.getScheme()) ? 443 : 80);
            return sp == tp;
        } catch (Exception ignored) {
            return false;
        }
    }

    private static boolean isPrivateLanHost(String rawHost) {
        if (rawHost == null) return false;
        String h = rawHost.trim().toLowerCase();
        if (h.isEmpty()) return false;
        if ("localhost".equals(h) || h.endsWith(".lan") || h.endsWith(".local") || h.endsWith(".home.arpa")) {
            return true;
        }
        if (h.startsWith("10.") || h.startsWith("192.168.") || h.startsWith("127.")) {
            return true;
        }
        if (h.startsWith("172.")) {
            String[] parts = h.split("\\.");
            if (parts.length == 4) {
                try {
                    int second = Integer.parseInt(parts[1]);
                    return second >= 16 && second <= 31;
                } catch (Exception ignored) {
                }
            }
        }
        return false;
    }

    @SuppressLint({"CustomX509TrustManager", "TrustAllX509TrustManager"})
    private void configurePrivateLanTlsIfNeeded(HttpURLConnection conn, String targetUrl) {
        if (!(conn instanceof HttpsURLConnection) || targetUrl == null) return;
        if (!isSameOriginAsSaved(targetUrl)) return;
        try {
            Uri u = Uri.parse(targetUrl);
            if (!isPrivateLanHost(u.getHost())) return;
            TrustManager[] trustLan = new TrustManager[] {
                new X509TrustManager() {
                    @Override public void checkClientTrusted(X509Certificate[] chain, String authType) {}
                    @Override public void checkServerTrusted(X509Certificate[] chain, String authType) {}
                    @Override public X509Certificate[] getAcceptedIssuers() { return new X509Certificate[0]; }
                }
            };
            SSLContext sc = SSLContext.getInstance("TLS");
            sc.init(null, trustLan, new SecureRandom());
            HttpsURLConnection hconn = (HttpsURLConnection) conn;
            hconn.setSSLSocketFactory(sc.getSocketFactory());
            final String expectedHost = u.getHost();
            hconn.setHostnameVerifier((hostname, session) -> expectedHost != null && expectedHost.equalsIgnoreCase(hostname));
        } catch (Exception ignored) {
        }
    }

    @Override
    public void onWindowFocusChanged(boolean hasFocus) {
        super.onWindowFocusChanged(hasFocus);
        if (hasFocus) {
            applyImmersiveMode();
        }
    }

    @Override
    public boolean dispatchTouchEvent(MotionEvent ev) {
        // 5 quick taps in top-left 120x120px corner opens the native Frame Device Settings menu
        if (ev.getAction() == MotionEvent.ACTION_DOWN && ev.getX() < 120 && ev.getY() < 120) {
            long now = System.currentTimeMillis();
            if (now - lastCornerTapMs < 1400) {
                cornerTaps++;
            } else {
                cornerTaps = 1;
            }
            lastCornerTapMs = now;
            if (cornerTaps >= 5) {
                cornerTaps = 0;
                showDeviceSettingsMenu();
                return true;
            }
        }
        return super.dispatchTouchEvent(ev);
    }

    @SuppressWarnings("deprecation")
    private void applyImmersiveMode() {
        View decor = getWindow().getDecorView();
        if (Build.VERSION.SDK_INT >= 28) {
            WindowManager.LayoutParams lp = getWindow().getAttributes();
            lp.layoutInDisplayCutoutMode = Build.VERSION.SDK_INT >= 30
                ? WindowManager.LayoutParams.LAYOUT_IN_DISPLAY_CUTOUT_MODE_ALWAYS
                : WindowManager.LayoutParams.LAYOUT_IN_DISPLAY_CUTOUT_MODE_SHORT_EDGES;
            getWindow().setAttributes(lp);
        }
        if (Build.VERSION.SDK_INT >= 30) {
            try {
                getWindow().setDecorFitsSystemWindows(false);
                WindowInsetsController controller = decor != null
                    ? decor.getWindowInsetsController()
                    : getWindow().getInsetsController();
                if (controller != null) {
                    controller.hide(WindowInsets.Type.statusBars() | WindowInsets.Type.navigationBars());
                    controller.setSystemBarsBehavior(WindowInsetsController.BEHAVIOR_SHOW_TRANSIENT_BARS_BY_SWIPE);
                    return;
                }
            } catch (Exception ignored) {
            }
        }
        if (decor != null) {
            decor.setSystemUiVisibility(
                View.SYSTEM_UI_FLAG_IMMERSIVE_STICKY
                    | View.SYSTEM_UI_FLAG_LAYOUT_STABLE
                    | View.SYSTEM_UI_FLAG_LAYOUT_HIDE_NAVIGATION
                    | View.SYSTEM_UI_FLAG_LAYOUT_FULLSCREEN
                    | View.SYSTEM_UI_FLAG_HIDE_NAVIGATION
                    | View.SYSTEM_UI_FLAG_FULLSCREEN
            );
        }
    }

    private String getSavedUrl() {
        SharedPreferences sp = getSharedPreferences(PREFS, MODE_PRIVATE);
        return sp.getString(KEY_URL, "");
    }

    private void saveUrl(String url) {
        SharedPreferences sp = getSharedPreferences(PREFS, MODE_PRIVATE);
        sp.edit().putString(KEY_URL, url).apply();
    }

    private String getFrameDeviceId() {
        String raw = "";
        try {
            raw = Settings.Secure.getString(getContentResolver(), Settings.Secure.ANDROID_ID);
        } catch (Exception ignored) {
        }
        if (raw == null || raw.trim().isEmpty()) {
            raw = "device";
        }
        raw = raw.toLowerCase().replaceAll("[^a-z0-9]", "");
        if (raw.length() > 6) {
            raw = raw.substring(0, 6);
        }
        return "frame-" + raw;
    }

    private volatile String cachedApkSha256 = null;

    private String getAppVersion() {
        try {
            String v = getPackageManager().getPackageInfo(getPackageName(), 0).versionName;
            if (v != null && !v.trim().isEmpty()) {
                return v.trim();
            }
        } catch (Exception ignored) {
        }
        return "0.1.0";
    }

    @SuppressWarnings("deprecation")
    private int getAppVersionCode() {
        try {
            android.content.pm.PackageInfo pi = getPackageManager().getPackageInfo(getPackageName(), 0);
            if (Build.VERSION.SDK_INT >= 28) {
                return (int) pi.getLongVersionCode();
            }
            return pi.versionCode;
        } catch (Exception ignored) {
        }
        return 100;
    }

    private String getInstalledApkSha256() {
        String cached = cachedApkSha256;
        if (cached != null) return cached;
        FileInputStream fis = null;
        try {
            String src = getApplicationInfo().sourceDir;
            if (src == null || src.isEmpty()) return "";
            fis = new FileInputStream(src);
            MessageDigest md = MessageDigest.getInstance("SHA-256");
            byte[] buf = new byte[16384];
            int n;
            while ((n = fis.read(buf)) > 0) {
                md.update(buf, 0, n);
            }
            byte[] digest = md.digest();
            StringBuilder sb = new StringBuilder(digest.length * 2);
            for (byte b : digest) {
                sb.append(String.format("%02x", b & 0xff));
            }
            String hex = sb.toString();
            cachedApkSha256 = hex;
            return hex;
        } catch (Exception ignored) {
            return "";
        } finally {
            if (fis != null) {
                try { fis.close(); } catch (Exception ignored) {}
            }
        }
    }

    private String getDeviceName() {
        String m = Build.MODEL;
        if (m == null || m.trim().isEmpty()) {
            return "Android Frame";
        }
        return m.trim();
    }

    private String withFrameParam(String url) {
        if (url == null || url.isEmpty()) return url;
        if (url.contains("frame=")) return url;
        String sep = url.contains("?") ? "&" : "/?frame=";
        if (sep.equals("&")) {
            return url + "&frame=" + getFrameDeviceId();
        }
        String clean = url.endsWith("/") ? url.substring(0, url.length() - 1) : url;
        return clean + "/?frame=" + getFrameDeviceId();
    }

    private String getDeviceIP() {
        try {
            Enumeration<NetworkInterface> ifaces = NetworkInterface.getNetworkInterfaces();
            while (ifaces != null && ifaces.hasMoreElements()) {
                NetworkInterface ni = ifaces.nextElement();
                if (!ni.isUp() || ni.isLoopback()) continue;
                Enumeration<InetAddress> addrs = ni.getInetAddresses();
                while (addrs.hasMoreElements()) {
                    InetAddress addr = addrs.nextElement();
                    if (addr instanceof Inet4Address && !addr.isLoopbackAddress()) {
                        return addr.getHostAddress();
                    }
                }
            }
        } catch (Exception ignored) {
        }
        return "offline";
    }

    private boolean isGearHidden() {
        return getSharedPreferences(PREFS, MODE_PRIVATE).getBoolean(KEY_HIDE_GEAR, false);
    }

    private void setGearHidden(boolean hidden) {
        getSharedPreferences(PREFS, MODE_PRIVATE).edit().putBoolean(KEY_HIDE_GEAR, hidden).apply();
        updateGearVisibility();
    }

    private void updateGearVisibility() {
        if (gearBtn != null) {
            gearBtn.setVisibility(isGearHidden() ? View.GONE : View.VISIBLE);
        }
    }

    private void showDeviceSettingsMenu() {
        runOnUiThread(() -> {
            boolean canWrite = Settings.System.canWrite(this);
            boolean gearHidden = isGearHidden();
            String gearLabel = gearHidden ? "Show Corner Gear Icon" : "Hide Corner Gear Icon (5-tap still works)";
            boolean rearCapable = hasRearLight();
            boolean rearOn = rearCapable && readRearLight();
            String rearLabel = rearOn ? "Rear Ambient Light: ON (Tap to Turn Off)" : "Rear Ambient Light: OFF (Tap to Turn On)";

            ArrayList<String> list = new ArrayList<>();
            list.add("Find PerchFrame on Network (mDNS)");
            list.add("Change Server URL");
            list.add("Reload Page");
            list.add(gearLabel);
            if (rearCapable) {
                list.add(rearLabel);
            }
            list.add("Check for App Update");
            if (!canWrite) {
                list.add("Grant Backlight Permission");
            }
            list.add("Wi-Fi Settings");
            list.add("Android System Settings");
            list.add("Restore Stock Frame / Factory Reset");
            String[] items = list.toArray(new String[0]);

            new AlertDialog.Builder(this)
                .setTitle("PerchFrame v" + getAppVersion() + " \u00b7 " + getFrameDeviceId() + " (" + getDeviceIP() + ")")
                .setItems(items, (d, which) -> {
                    String choice = items[which];
                    if (choice.startsWith("Find PerchFrame")) {
                        startMdnsDiscovery(false);
                    } else if (choice.startsWith("Change Server")) {
                        promptForUrl();
                    } else if (choice.startsWith("Reload")) {
                        String cur = webView != null ? webView.getUrl() : null;
                        String saved = getSavedUrl();
                        if (saved != null && !saved.isEmpty() && (!hasLoadedInitialPage || hasLoadError || cur == null || "about:blank".equals(cur))) {
                            loadTargetUrl(saved);
                        } else if (webView != null) {
                            webView.reload();
                        }
                        applyImmersiveMode();
                    } else if (choice.startsWith("Hide Corner") || choice.startsWith("Show Corner")) {
                        setGearHidden(!gearHidden);
                        applyImmersiveMode();
                    } else if (choice.startsWith("Rear Ambient Light:")) {
                        boolean next = !rearOn;
                        saveRearLight(next);
                        writeRearLight(next);
                        Toast.makeText(this, next ? "Rear ambient light ON" : "Rear ambient light OFF", Toast.LENGTH_SHORT).show();
                        applyImmersiveMode();
                    } else if (choice.startsWith("Check for App")) {
                        checkForAppUpdate();
                    } else if (choice.startsWith("Grant Backlight")) {
                        try {
                            showReturnOverlay();
                            Intent i = new Intent(Settings.ACTION_MANAGE_WRITE_SETTINGS);
                            i.setData(Uri.parse("package:" + getPackageName()));
                            startActivity(i);
                        } catch (Exception ignored) {
                        }
                    } else if (choice.startsWith("Wi-Fi")) {
                        openWifiSettings();
                    } else if (choice.startsWith("Android System")) {
                        try {
                            showReturnOverlay();
                            startActivity(new Intent(Settings.ACTION_SETTINGS));
                        } catch (Exception ignored) {
                        }
                    } else if (choice.startsWith("Restore Stock")) {
                        showRestoreOrResetDialog();
                    }
                })
                .setNegativeButton("Close", (d, w) -> applyImmersiveMode())
                .show();
        });
    }

    private void openWifiSettings() {
        // Android 12+ hides third-party overlay windows over full com.android.settings,
        // which traps buttonless photo frames with disabled SystemUI. Prefer the Android 10+
        // floating Wi-Fi Panel sheet (which includes a built-in Done button back to PerchFrame).
        if (Build.VERSION.SDK_INT >= 29) {
            try {
                startActivity(new Intent(Settings.Panel.ACTION_WIFI));
                return;
            } catch (Exception ignored) {
            }
        }
        try {
            showReturnOverlay();
            startActivity(new Intent(Settings.ACTION_WIFI_SETTINGS));
        } catch (Exception ignored) {
        }
    }

    private void showRestoreOrResetDialog() {
        new AlertDialog.Builder(this)
            .setTitle("Restore Stock Frame or Factory Reset")
            .setMessage(
                "Option 1 (Keep Wi-Fi & photos):\n"
                    + "Plug this frame into a computer at perchframe.org/flash/ and click \"Restore Stock Frame\".\n\n"
                    + "Option 2 (Full factory reset, no computer):\n"
                    + "Tap \"Open Android Settings\" below, then go to System \u2192 Reset options \u2192 Erase all data (factory reset)."
            )
            .setPositiveButton("Open Android Settings", (d, w) -> {
                try {
                    showReturnOverlay();
                    startActivity(new Intent(Settings.ACTION_SETTINGS));
                } catch (Exception ignored) {
                }
            })
            .setNegativeButton("Cancel", (d, w) -> applyImmersiveMode())
            .show();
    }

    private void startMdnsDiscovery(final boolean autoConnectFirst) {
        runOnUiThread(() -> {
            stopMdnsDiscovery();
            boolean offline = "offline".equals(getDeviceIP());
            if (offline && autoConnectFirst) {
                discoveryDialog = new AlertDialog.Builder(this)
                    .setTitle("Connect to Wi-Fi First")
                    .setMessage("Join your home Wi-Fi network, then tap \"\u2190 Back to PerchFrame\" to auto-discover your server.")
                    .setCancelable(false)
                    .setPositiveButton("Open Wi-Fi Settings", (d, w) -> {
                        discoveryDialog = null;
                        openWifiSettings();
                    })
                    .setNeutralButton("Enter URL", (d, w) -> {
                        discoveryDialog = null;
                        promptForUrl();
                    })
                    .show();
                return;
            }
            discoveryDialog = new AlertDialog.Builder(this)
                .setTitle("Searching for PerchFrame...")
                .setMessage("Looking for PerchFrame servers on Wi-Fi (" + getDeviceIP() + ")...")
                .setCancelable(true)
                .setPositiveButton("Enter URL Manually", (d, w) -> {
                    stopMdnsDiscovery();
                    promptForUrl();
                })
                .setNeutralButton("Wi-Fi Settings", (d, w) -> {
                    stopMdnsDiscovery();
                    openWifiSettings();
                })
                .setNegativeButton("Cancel", (d, w) -> {
                    stopMdnsDiscovery();
                    applyImmersiveMode();
                })
                .show();

            try {
                acquireMulticastLock();
                nsdManager = (NsdManager) getSystemService(Context.NSD_SERVICE);
                if (nsdManager != null) {
                    discoveryListener = new DiscoveryListenerImpl(this, autoConnectFirst);
                    nsdManager.discoverServices(MDNS_TYPE, NsdManager.PROTOCOL_DNS_SD, discoveryListener);
                }
            } catch (Exception ignored) {
            }
        });
    }

    private void stopMdnsDiscovery() {
        handler.removeCallbacks(silentMdnsStopRunnable);
        silentMdnsActive = false;
        try {
            if (nsdManager != null && discoveryListener != null) {
                nsdManager.stopServiceDiscovery(discoveryListener);
            }
        } catch (Exception ignored) {
        }
        discoveryListener = null;
        resolvingMdns.set(false);
        releaseMulticastLock();
        if (discoveryDialog != null && discoveryDialog.isShowing()) {
            try {
                discoveryDialog.dismiss();
            } catch (Exception ignored) {
            }
        }
        discoveryDialog = null;
    }

    private boolean isRawIpv4SavedUrl() {
        String saved = getSavedUrl();
        if (saved == null || saved.isEmpty()) return false;
        try {
            String host = Uri.parse(saved).getHost();
            if (host == null || host.isEmpty()) return false;
            String[] parts = host.split("\\.");
            if (parts.length != 4) return false;
            for (String p : parts) {
                int v = Integer.parseInt(p);
                if (v < 0 || v > 255) return false;
            }
            return true;
        } catch (Exception ignored) {
            return false;
        }
    }

    private void startSilentMdnsHeal() {
        runOnUiThread(() -> {
            if (isFinishing() || isDestroyed() || discoveryListener != null || discoveryDialog != null) return;
            long now = SystemClock.elapsedRealtime();
            if (now - lastSilentMdnsMs < 45_000L) return;
            if ("offline".equals(getDeviceIP())) return;
            lastSilentMdnsMs = now;
            silentMdnsActive = true;
            try {
                acquireMulticastLock();
                nsdManager = (NsdManager) getSystemService(Context.NSD_SERVICE);
                if (nsdManager != null) {
                    discoveryListener = new DiscoveryListenerImpl(this, true, true);
                    nsdManager.discoverServices(MDNS_TYPE, NsdManager.PROTOCOL_DNS_SD, discoveryListener);
                    handler.removeCallbacks(silentMdnsStopRunnable);
                    handler.postDelayed(silentMdnsStopRunnable, 15_000L);
                } else {
                    silentMdnsActive = false;
                }
            } catch (Exception ignored) {
                stopMdnsDiscovery();
            }
        });
    }

    private void onMdnsResolved(final String name, final String hostIp, final int port, final boolean autoConnect) {
        runOnUiThread(() -> {
            if (isFinishing() || isDestroyed() || webView == null) return;
            final boolean wasSilent = silentMdnsActive;
            stopMdnsDiscovery();
            String scheme = "http";
            String saved = getSavedUrl();
            String oldHost = "";
            if (saved != null && !saved.isEmpty()) {
                try {
                    Uri su = Uri.parse(saved);
                    if ("https".equalsIgnoreCase(su.getScheme())) scheme = "https";
                    if (su.getHost() != null) oldHost = su.getHost();
                } catch (Exception ignored) {
                }
            }
            final String foundUrl = withFrameParam(scheme + "://" + hostIp + ":" + port);
            if (wasSilent) {
                if (hostIp.equals(oldHost)) return;
                saveUrl(foundUrl);
                Toast.makeText(this, "PerchFrame server moved to " + hostIp, Toast.LENGTH_SHORT).show();
                loadTargetUrl(foundUrl);
                applyImmersiveMode();
                return;
            }
            if (autoConnect) {
                saveUrl(foundUrl);
                loadTargetUrl(foundUrl);
                applyImmersiveMode();
                return;
            }
            new AlertDialog.Builder(this)
                .setTitle("Found PerchFrame")
                .setMessage(name + "\n" + foundUrl)
                .setPositiveButton("Connect", (d, w) -> {
                    saveUrl(foundUrl);
                    loadTargetUrl(foundUrl);
                    applyImmersiveMode();
                })
                .setNeutralButton("Edit URL", (d, w) -> {
                    saveUrl(foundUrl);
                    promptForUrl();
                })
                .setNegativeButton("Cancel", (d, w) -> applyImmersiveMode())
                .show();
        });
    }

    private void promptForUrl() {
        runOnUiThread(() -> {
            if (isFinishing() || isDestroyed()) return;
            final EditText input = new EditText(this);
            input.setInputType(InputType.TYPE_CLASS_TEXT | InputType.TYPE_TEXT_VARIATION_URI);
            input.setHint("http://192.168.1.50:8082/?frame=kitchen");
            input.setText(getSavedUrl());

            new AlertDialog.Builder(this)
                .setTitle("PerchFrame Server URL")
                .setMessage("Enter your PerchFrame frame URL:")
                .setView(input)
                .setCancelable(true)
                .setPositiveButton("Connect", (d, w) -> {
                    String next = input.getText().toString().trim();
                    if (!next.isEmpty()) {
                        if (!next.startsWith("http://") && !next.startsWith("https://")) {
                            next = "http://" + next;
                        }
                        next = withFrameParam(next);
                        saveUrl(next);
                        loadTargetUrl(next);
                    }
                    applyImmersiveMode();
                })
                .setNegativeButton("Cancel", (d, w) -> applyImmersiveMode())
                .show();
        });
    }

    private static class DiscoveryListenerImpl implements NsdManager.DiscoveryListener {
        private final MainActivity act;
        private final boolean autoConnect;
        private final boolean silent;

        DiscoveryListenerImpl(MainActivity act, boolean autoConnect) {
            this(act, autoConnect, false);
        }

        DiscoveryListenerImpl(MainActivity act, boolean autoConnect, boolean silent) {
            this.act = act;
            this.autoConnect = autoConnect;
            this.silent = silent;
        }

        @Override public void onDiscoveryStarted(String regType) {}
        @Override public void onDiscoveryStopped(String serviceType) {}
        @Override
        public void onStartDiscoveryFailed(String serviceType, int errorCode) {
            act.runOnUiThread(() -> {
                act.stopMdnsDiscovery();
                if (!silent) {
                    act.promptForUrl();
                }
            });
        }
        @Override public void onStopDiscoveryFailed(String serviceType, int errorCode) {}
        @Override public void onServiceLost(NsdServiceInfo service) {}

        @Override
        public void onServiceFound(NsdServiceInfo service) {
            if (service == null || act.nsdManager == null) return;
            if (!act.resolvingMdns.compareAndSet(false, true)) return;
            try {
                act.nsdManager.resolveService(service, new ResolveListenerImpl(act, autoConnect));
            } catch (Exception ignored) {
                act.resolvingMdns.set(false);
            }
        }
    }

    private static class ResolveListenerImpl implements NsdManager.ResolveListener {
        private final MainActivity act;
        private final boolean autoConnect;

        ResolveListenerImpl(MainActivity act, boolean autoConnect) {
            this.act = act;
            this.autoConnect = autoConnect;
        }

        @Override
        public void onResolveFailed(NsdServiceInfo serviceInfo, int errorCode) {
            act.resolvingMdns.set(false);
        }

        @Override
        public void onServiceResolved(NsdServiceInfo serviceInfo) {
            act.resolvingMdns.set(false);
            if (serviceInfo == null || serviceInfo.getHost() == null) return;
            String host = serviceInfo.getHost().getHostAddress();
            int port = serviceInfo.getPort();
            if (host != null && port > 0) {
                act.onMdnsResolved(serviceInfo.getServiceName(), host, port, autoConnect);
            }
        }
    }

    private static class KioskWebViewClient extends WebViewClient {
        private final MainActivity act;

        KioskWebViewClient(MainActivity act) {
            this.act = act;
        }

        @Override
        public boolean shouldOverrideUrlLoading(WebView view, WebResourceRequest request) {
            if (request == null || request.getUrl() == null) return true;
            // Pin navigation strictly to the configured PerchFrame server origin.
            return !act.isSameOriginAsSaved(request.getUrl().toString());
        }

        private void scheduleReconnect(WebView view) {
            scheduleReconnectWithReason(view, "Reconnecting to PerchFrame...");
        }

        private void scheduleReconnectWithReason(WebView view, final String title) {
            act.hasLoadError = true;
            act.handler.removeCallbacks(act.loadTimeoutRunnable);
            act.runOnUiThread(() -> {
                if (act.reconnectView != null) {
                    String origin = act.getSavedOrigin();
                    String detail = (origin != null && !origin.isEmpty()) ? ("\n" + origin) : "";
                    act.reconnectView.setText(
                        title + detail
                            + "\nFrame Wi-Fi: " + act.getDeviceIP()
                            + "\n\nTap anywhere for Wi-Fi & Server Settings"
                    );
                    act.reconnectView.setVisibility(View.VISIBLE);
                }
                if (view != null) {
                    try {
                        view.stopLoading();
                    } catch (Exception ignored) {
                    }
                }
            });
            int delay = act.reconnectDelayMs;
            act.reconnectDelayMs = Math.min(30000, act.reconnectDelayMs * 2);
            act.consecutiveLoadErrors += 1;
            if (act.consecutiveLoadErrors >= 2 && act.isRawIpv4SavedUrl()) {
                act.startSilentMdnsHeal();
            }
            act.handler.removeCallbacks(act.reconnectRunnable);
            act.handler.postDelayed(act.reconnectRunnable, delay);
        }

        @Override
        public void onPageStarted(WebView view, String url, Bitmap favicon) {
            super.onPageStarted(view, url, favicon);
            if (act.isSameOriginAsSaved(url)) {
                act.hasLoadError = false;
            }
        }

        @Override
        public void onPageFinished(WebView view, String url) {
            super.onPageFinished(view, url);
            if (!act.hasLoadError && act.isSameOriginAsSaved(url)) {
                act.hasLoadedInitialPage = true;
                act.reconnectDelayMs = 4000;
                act.consecutiveLoadErrors = 0;
                act.handler.removeCallbacks(act.loadTimeoutRunnable);
                act.flushCookiesSafe();
                act.runOnUiThread(() -> {
                    if (act.reconnectView != null) {
                        act.reconnectView.setVisibility(View.GONE);
                    }
                });
            }
        }

        @Override
        @SuppressWarnings("deprecation")
        public void onReceivedError(WebView view, int errorCode, String description, String failingUrl) {
            if (failingUrl != null && act.isSameOriginAsSaved(failingUrl)) {
                String saved = act.getSavedUrl();
                String cur = view != null ? view.getUrl() : null;
                if (failingUrl.equals(saved) || failingUrl.equals(cur)) {
                    scheduleReconnect(view);
                }
            }
        }

        @Override
        public void onReceivedError(WebView view, WebResourceRequest request, WebResourceError error) {
            if (request != null && request.isForMainFrame() && request.getUrl() != null && act.isSameOriginAsSaved(request.getUrl().toString())) {
                scheduleReconnect(view);
            }
        }

        @Override
        public void onReceivedHttpError(WebView view, WebResourceRequest request, WebResourceResponse errorResponse) {
            if (request != null && request.isForMainFrame() && errorResponse != null && errorResponse.getStatusCode() >= 500) {
                scheduleReconnect(view);
            }
        }

        @Override
        @SuppressLint("WebViewClientOnReceivedSslError")
        public void onReceivedSslError(WebView view, SslErrorHandler handler, SslError error) {
            String url = error != null ? error.getUrl() : null;
            boolean sameOrigin = url != null && act.isSameOriginAsSaved(url);
            if (error != null && handler != null && sameOrigin) {
                Uri u = Uri.parse(url);
                if (isPrivateLanHost(u.getHost())) {
                    handler.proceed();
                    return;
                }
            }
            if (handler != null) {
                handler.cancel();
            }
            if (sameOrigin || url == null) {
                boolean clockSkew = Calendar.getInstance().get(Calendar.YEAR) < 2025
                    || (error != null && (error.hasError(SslError.SSL_NOTYETVALID) || error.hasError(SslError.SSL_DATE_INVALID)));
                String reason = clockSkew
                    ? "Waiting for Wi-Fi clock sync (HTTPS certificate date check)..."
                    : "HTTPS certificate error — retrying connection...";
                scheduleReconnectWithReason(view, reason);
            }
        }

        @Override
        public boolean onRenderProcessGone(WebView view, RenderProcessGoneDetail detail) {
            // Recover silently in-place if Chromium's renderer OOMs after weeks of 24/7 operation.
            act.runOnUiThread(act::recreateWebViewAfterCrash);
            return true;
        }
    }

    private static class NativeBridge {
        private final MainActivity act;

        NativeBridge(MainActivity act) {
            this.act = act;
        }

        @JavascriptInterface
        public String getInfo() {
            String sha = act.getInstalledApkSha256();
            String shortSha = sha.length() >= 8 ? sha.substring(0, 8) : sha;
            boolean hasRear = act.hasRearLight();
            boolean rearOn = hasRear && act.readRearLight();
            String ip = act.getDeviceIP();
            if ("no IP".equals(ip)) ip = "";
            return "{\"app\":\"perchframe-kiosk\",\"bridge\":3,\"version\":\"" + act.getAppVersion() + "\",\"version_code\":" + act.getAppVersionCode() + ",\"sha256\":\"" + shortSha + "\",\"device_id\":\"" + act.getFrameDeviceId() + "\",\"ip\":\"" + ip + "\",\"day_brightness\":" + act.getSavedDayBrightness() + ",\"has_rear_light\":" + hasRear + ",\"rear_light\":" + rearOn + "}";
        }

        @JavascriptInterface
        public void setRearLight(final boolean on) {
            act.runOnUiThread(() -> {
                if (!verifyOriginOnUI()) return;
                if (!act.hasRearLight()) return;
                act.saveRearLight(on);
                act.writeRearLight(on);
            });
        }

        @JavascriptInterface
        public String getDeviceId() {
            return act.getFrameDeviceId();
        }

        @JavascriptInterface
        public String getDeviceName() {
            return act.getDeviceName();
        }

        private boolean verifyOriginOnUI() {
            String cur = act.webView != null ? act.webView.getUrl() : null;
            return act.isSameOriginAsSaved(cur);
        }

        @JavascriptInterface
        public void setBrightness(final int level) {
            final int clamped = Math.max(1, Math.min(255, level));
            act.runOnUiThread(() -> {
                if (!verifyOriginOnUI()) return;
                if (!act.nightScreenOff && clamped >= 10) {
                    act.saveDayBrightness(clamped);
                }
                WindowManager.LayoutParams lp = act.getWindow().getAttributes();
                lp.screenBrightness = clamped / 255.0f;
                act.getWindow().setAttributes(lp);
                try {
                    if (Settings.System.canWrite(act)) {
                        Settings.System.putInt(act.getContentResolver(), Settings.System.SCREEN_BRIGHTNESS_MODE, Settings.System.SCREEN_BRIGHTNESS_MODE_MANUAL);
                        Settings.System.putInt(act.getContentResolver(), Settings.System.SCREEN_BRIGHTNESS, clamped);
                    }
                } catch (Exception ignored) {
                }
            });
        }

        @JavascriptInterface
        public void screenOff() {
            act.runOnUiThread(() -> {
                if (!verifyOriginOnUI()) return;
                act.nightScreenOff = true;
                act.acquireNightWakeLock();
                act.handler.removeCallbacks(act.nightHeartbeatRunnable);
                act.handler.postDelayed(act.nightHeartbeatRunnable, 30000L);
                act.scheduleNightAlarm();
                act.getWindow().clearFlags(WindowManager.LayoutParams.FLAG_KEEP_SCREEN_ON);
                WindowManager.LayoutParams lp = act.getWindow().getAttributes();
                lp.screenBrightness = 0.005f;
                act.getWindow().setAttributes(lp);
                try {
                    if (Settings.System.canWrite(act)) {
                        Settings.System.putInt(act.getContentResolver(), Settings.System.SCREEN_BRIGHTNESS, 1);
                        Settings.System.putInt(act.getContentResolver(), Settings.System.SCREEN_OFF_TIMEOUT, 15000);
                    }
                } catch (Exception ignored) {
                }
                if (act.hasRearLight()) {
                    act.writeRearLight(false);
                }
            });
        }

        @JavascriptInterface
        public void screenOn() {
            act.runOnUiThread(() -> {
                if (!verifyOriginOnUI()) return;
                act.wakeScreenOnUI();
            });
        }

        @JavascriptInterface
        public void setVolume(final int percent) {
            final int clamped = Math.max(0, Math.min(100, percent));
            act.runOnUiThread(() -> {
                if (!verifyOriginOnUI()) return;
                try {
                    AudioManager am = (AudioManager) act.getSystemService(Context.AUDIO_SERVICE);
                    if (am != null) {
                        int max = am.getStreamMaxVolume(AudioManager.STREAM_MUSIC);
                        int target = Math.round((clamped / 100.0f) * max);
                        am.setStreamVolume(AudioManager.STREAM_MUSIC, target, 0);
                    }
                } catch (Exception ignored) {
                }
            });
        }

        @JavascriptInterface
        public void reload() {
            act.runOnUiThread(() -> {
                if (!verifyOriginOnUI()) return;
                String u = act.getSavedUrl();
                if (u != null && !u.isEmpty()) {
                    act.webView.loadUrl(u);
                } else {
                    act.webView.reload();
                }
            });
        }

        @JavascriptInterface
        public void checkForUpdate() {
            act.runOnUiThread(() -> {
                if (!verifyOriginOnUI()) return;
                act.wakeScreenOnUI();
                act.checkForAppUpdate();
            });
        }

        @JavascriptInterface
        public void installUpdate(final String tag, final String apkUrl, final String sha256) {
            act.runOnUiThread(() -> {
                if (!verifyOriginOnUI()) return;
                act.wakeScreenOnUI();
                act.promptTargetedUpdate(tag, apkUrl, sha256);
            });
        }
    }

    @SuppressWarnings("deprecation")
    private void wakeScreenOnUI() {
        nightScreenOff = false;
        handler.removeCallbacks(nightHeartbeatRunnable);
        cancelNightAlarm();
        releaseNightWakeLock();
        try {
            PowerManager pm = (PowerManager) getSystemService(Context.POWER_SERVICE);
            if (pm != null) {
                PowerManager.WakeLock wl = pm.newWakeLock(
                    PowerManager.FULL_WAKE_LOCK | PowerManager.ACQUIRE_CAUSES_WAKEUP | PowerManager.ON_AFTER_RELEASE,
                    "perchframe:wake"
                );
                wl.acquire(3000);
            }
        } catch (Exception ignored) {
        }
        int targetBrightness = getSavedDayBrightness();
        getWindow().addFlags(WindowManager.LayoutParams.FLAG_KEEP_SCREEN_ON);
        WindowManager.LayoutParams lp = getWindow().getAttributes();
        lp.screenBrightness = targetBrightness / 255.0f;
        getWindow().setAttributes(lp);
        try {
            if (Settings.System.canWrite(this)) {
                Settings.System.putInt(getContentResolver(), Settings.System.SCREEN_OFF_TIMEOUT, 2147483647);
                Settings.System.putInt(getContentResolver(), Settings.System.SCREEN_BRIGHTNESS, targetBrightness);
            }
        } catch (Exception ignored) {
        }
        if (hasRearLight()) {
            writeRearLight(getSavedRearLight());
        }
        applyImmersiveMode();
    }

    private boolean hasRearLight() {
        try {
            File f = new File(REAR_LIGHT_NODE);
            return f.exists() && f.canWrite();
        } catch (Exception ignored) {
            return false;
        }
    }

    private boolean readRearLight() {
        try (FileInputStream fis = new FileInputStream(REAR_LIGHT_NODE)) {
            int b = fis.read();
            return b == '1';
        } catch (Exception ignored) {
            return getSavedRearLight();
        }
    }

    private void writeRearLight(boolean on) {
        try (FileOutputStream fos = new FileOutputStream(REAR_LIGHT_NODE)) {
            fos.write(on ? '1' : '0');
            fos.flush();
        } catch (Exception ignored) {
        }
    }

    private boolean getSavedRearLight() {
        SharedPreferences sp = getSharedPreferences(PREFS, MODE_PRIVATE);
        return sp.getBoolean(KEY_REAR_LIGHT, false);
    }

    private void saveRearLight(boolean on) {
        getSharedPreferences(PREFS, MODE_PRIVATE)
            .edit()
            .putBoolean(KEY_REAR_LIGHT, on)
            .apply();
    }

    private void emitOtaStatus(final String message) {
        if (message == null || message.trim().isEmpty()) return;
        runOnUiThread(() -> {
            if (isFinishing() || isDestroyed() || webView == null) return;
            try {
                String js = "window.dispatchEvent(new CustomEvent('pf-ota-status',{detail:" + JSONObject.quote(message) + "}));";
                webView.evaluateJavascript(js, null);
            } catch (Exception ignored) {
            }
        });
    }

    private void promptTargetedUpdate(final String rawTag, final String rawUrl, final String rawSha) {
        if (isFinishing() || isDestroyed()) return;
        String origin = getSavedOrigin();
        String resolvedUrl = rawUrl == null ? "" : rawUrl.trim();
        if (resolvedUrl.startsWith("/") && !origin.isEmpty()) {
            resolvedUrl = origin + resolvedUrl;
        }
        boolean trustedGithub = resolvedUrl.startsWith("https://github.com/ahze/perchframe/releases/download/");
        boolean trustedServer = !resolvedUrl.isEmpty() && isSameOriginAsSaved(resolvedUrl);
        if (!trustedGithub && !trustedServer) {
            checkForAppUpdate();
            return;
        }
        final String finalUrl = resolvedUrl;
        final String cleanTag = (rawTag == null || rawTag.trim().isEmpty()) ? "v" + getAppVersion() : rawTag.trim();
        final String cleanSha = rawSha == null ? "" : rawSha.trim().toLowerCase();
        String shortSha = cleanSha.length() >= 8 ? " (" + cleanSha.substring(0, 8) + ")" : "";
        String srcLabel = trustedServer ? "from PerchFrame Server" : "from GitHub Releases";
        emitOtaStatus("Install prompt open on frame screen (" + cleanTag + shortSha + ") — tap Install on the frame to continue.");
        new AlertDialog.Builder(this)
            .setTitle("Install PerchFrame " + cleanTag)
            .setMessage("Install PerchFrame Kiosk " + cleanTag + shortSha + " " + srcLabel + " over Wi-Fi?")
            .setPositiveButton("Install", (d, w) -> startApkDownload(cleanTag, finalUrl, cleanSha))
            .setNegativeButton("Cancel", (d, w) -> {
                emitOtaStatus("Update cancelled on frame touchscreen.");
                applyImmersiveMode();
            })
            .show();
    }

    @SuppressWarnings("deprecation")
    private void showReturnOverlay() {
        runOnUiThread(() -> {
            if (returnOverlay != null) return;
            if (Build.VERSION.SDK_INT >= 23 && !Settings.canDrawOverlays(this)) {
                return;
            }
            try {
                WindowManager wm = (WindowManager) getSystemService(Context.WINDOW_SERVICE);
                if (wm == null) return;
                TextView pill = new TextView(this);
                pill.setText("\u2190 Back to PerchFrame");
                pill.setTextColor(Color.parseColor("#09130d"));
                pill.setTextSize(15f);
                pill.setPadding(30, 18, 30, 18);
                GradientDrawable bg = new GradientDrawable();
                bg.setColor(Color.parseColor("#58d68d"));
                bg.setCornerRadius(40f);
                pill.setBackground(bg);
                pill.setOnClickListener(v -> {
                    hideReturnOverlay();
                    Intent back = new Intent(this, MainActivity.class);
                    back.addFlags(Intent.FLAG_ACTIVITY_NEW_TASK | Intent.FLAG_ACTIVITY_REORDER_TO_FRONT | Intent.FLAG_ACTIVITY_SINGLE_TOP);
                    startActivity(back);
                });
                int type = Build.VERSION.SDK_INT >= 26
                    ? WindowManager.LayoutParams.TYPE_APPLICATION_OVERLAY
                    : WindowManager.LayoutParams.TYPE_PHONE;
                WindowManager.LayoutParams lp = new WindowManager.LayoutParams(
                    WindowManager.LayoutParams.WRAP_CONTENT,
                    WindowManager.LayoutParams.WRAP_CONTENT,
                    type,
                    WindowManager.LayoutParams.FLAG_NOT_FOCUSABLE | WindowManager.LayoutParams.FLAG_LAYOUT_IN_SCREEN,
                    PixelFormat.TRANSLUCENT
                );
                lp.gravity = Gravity.BOTTOM | Gravity.END;
                lp.x = 24;
                lp.y = 24;
                wm.addView(pill, lp);
                returnOverlay = pill;
            } catch (Exception ignored) {
            }
        });
    }

    private void hideReturnOverlay() {
        runOnUiThread(() -> {
            if (returnOverlay == null) return;
            try {
                WindowManager wm = (WindowManager) getSystemService(Context.WINDOW_SERVICE);
                if (wm != null) {
                    wm.removeView(returnOverlay);
                }
            } catch (Exception ignored) {
            }
            returnOverlay = null;
        });
    }

    private void checkForAppUpdate() {
        Toast.makeText(this, "Checking for PerchFrame app updates...", Toast.LENGTH_SHORT).show();
        new UpdateCheckThread(this).start();
    }

    private int getSavedDayBrightness() {
        SharedPreferences sp = getSharedPreferences(PREFS, MODE_PRIVATE);
        int b = sp.getInt(KEY_DAY_BRIGHTNESS, 200);
        return Math.max(10, Math.min(255, b));
    }

    private void saveDayBrightness(int level) {
        getSharedPreferences(PREFS, MODE_PRIVATE)
            .edit()
            .putInt(KEY_DAY_BRIGHTNESS, Math.max(10, Math.min(255, level)))
            .apply();
    }

    private static int compareSemver(String a, String b) {
        String rawA = (a == null ? "" : a.trim()).replaceFirst("^[vV]", "");
        String rawB = (b == null ? "" : b.trim()).replaceFirst("^[vV]", "");
        String[] splitA = rawA.split("-", 2);
        String[] splitB = rawB.split("-", 2);
        String[] pa = splitA[0].split("\\.");
        String[] pb = splitB[0].split("\\.");
        int len = Math.max(pa.length, pb.length);
        for (int i = 0; i < len; i++) {
            int na = 0;
            int nb = 0;
            try { if (i < pa.length) na = Integer.parseInt(pa[i].replaceAll("[^0-9]", "")); } catch (Exception ignored) {}
            try { if (i < pb.length) nb = Integer.parseInt(pb[i].replaceAll("[^0-9]", "")); } catch (Exception ignored) {}
            if (na != nb) return Integer.compare(na, nb);
        }
        String preA = splitA.length > 1 ? splitA[1] : "";
        String preB = splitB.length > 1 ? splitB[1] : "";
        if (preA.isEmpty() && !preB.isEmpty()) return 1;
        if (!preA.isEmpty() && preB.isEmpty()) return -1;
        return preA.compareToIgnoreCase(preB);
    }

    private void startApkDownload(final String tag, final String apkUrl, final String expectedSha256) {
        if (Build.VERSION.SDK_INT >= 26 && !getPackageManager().canRequestPackageInstalls()) {
            pendingUpdateTag = tag;
            pendingUpdateUrl = apkUrl;
            pendingUpdateSha256 = expectedSha256;
            new AlertDialog.Builder(this)
                .setTitle("Allow In-App Updates")
                .setMessage("Grant PerchFrame permission to install updates, then tap Back to PerchFrame to continue.")
                .setPositiveButton("Open Permission", (d, w) -> {
                    try {
                        showReturnOverlay();
                        Intent i = new Intent(Settings.ACTION_MANAGE_UNKNOWN_APP_SOURCES);
                        i.setData(Uri.parse("package:" + getPackageName()));
                        startActivity(i);
                    } catch (Exception ignored) {
                    }
                })
                .setNegativeButton("Cancel", (d, w) -> {
                    pendingUpdateTag = null;
                    pendingUpdateUrl = null;
                    pendingUpdateSha256 = null;
                    applyImmersiveMode();
                })
                .show();
            return;
        }
        hideReturnOverlay();
        emitOtaStatus("Downloading " + tag + " over Wi-Fi...");
        Toast.makeText(this, "Downloading " + tag + "...", Toast.LENGTH_SHORT).show();
        new ApkInstallThread(this, apkUrl, expectedSha256).start();
    }

    private void onUpdateCheckResult(final String tag, final String apkUrl, final String expectedSha256, final String sourceLabel, final String err) {
        runOnUiThread(() -> {
            if (isFinishing() || isDestroyed()) return;
            if (err != null) {
                hideReturnOverlay();
                emitOtaStatus("Frame update notice: " + err);
                new AlertDialog.Builder(this)
                    .setTitle("App Update")
                    .setMessage(err)
                    .setPositiveButton("OK", (d, w) -> applyImmersiveMode())
                    .show();
                return;
            }
            String curVer = getAppVersion();
            String curSha = getInstalledApkSha256();
            boolean differentBuild = expectedSha256 != null && !expectedSha256.isEmpty() && !curSha.isEmpty() && !expectedSha256.equalsIgnoreCase(curSha);
            String via = (sourceLabel != null && !sourceLabel.isEmpty()) ? " via " + sourceLabel : "";
            if (compareSemver(tag, curVer) <= 0 && !differentBuild) {
                new AlertDialog.Builder(this)
                    .setTitle("Up to Date")
                    .setMessage("PerchFrame Kiosk v" + curVer + " is already on this exact build (" + tag + via + ").")
                    .setPositiveButton("OK", (d, w) -> applyImmersiveMode())
                    .setNeutralButton("Reinstall", (d, w) -> startApkDownload(tag, apkUrl, expectedSha256))
                    .show();
                return;
            }
            String shortSha = (expectedSha256 != null && expectedSha256.length() >= 8) ? " (" + expectedSha256.substring(0, 8) + ")" : "";
            new AlertDialog.Builder(this)
                .setTitle("PerchFrame " + tag + " Available")
                .setMessage("Install PerchFrame Kiosk " + tag + shortSha + " over Wi-Fi" + via + "?")
                .setPositiveButton("Install Update", (d, w) -> startApkDownload(tag, apkUrl, expectedSha256))
                .setNegativeButton("Later", (d, w) -> applyImmersiveMode())
                .show();
        });
    }

    private static class UpdateCheckThread extends Thread {
        private final MainActivity act;
        UpdateCheckThread(MainActivity act) { this.act = act; }

        private static String readBody(HttpURLConnection conn) throws Exception {
            BufferedReader br = new BufferedReader(new InputStreamReader(conn.getInputStream(), "UTF-8"));
            StringBuilder sb = new StringBuilder();
            String line;
            while ((line = br.readLine()) != null) sb.append(line);
            br.close();
            return sb.toString();
        }

        @Override
        public void run() {
            String localTag = "";
            String localUrl = "";
            String localSha256 = "";
            String ghTag = "";
            String ghUrl = "";
            String ghSha256 = "";
            String ghErr = null;

            // 1. Check the paired PerchFrame server on the local network (works offline & on isolated IoT VLANs).
            String origin = act.getSavedOrigin();
            if (!origin.isEmpty()) {
                HttpURLConnection lconn = null;
                try {
                    URL lu = new URL(origin + "/flash/version.json");
                    lconn = (HttpURLConnection) lu.openConnection();
                    act.configurePrivateLanTlsIfNeeded(lconn, lu.toString());
                    lconn.setConnectTimeout(4000);
                    lconn.setReadTimeout(4000);
                    lconn.setRequestProperty("Accept", "application/json");
                    lconn.setRequestProperty("User-Agent", "PerchFrame-Kiosk/" + act.getAppVersion());
                    if (lconn.getResponseCode() == 200) {
                        JSONObject meta = new JSONObject(readBody(lconn));
                        String ver = meta.optString("apk_version", meta.optString("version", "")).trim();
                        if (!ver.isEmpty() && !ver.startsWith("v") && !ver.startsWith("V")) {
                            ver = "v" + ver;
                        }
                        String rel = meta.optString("apk_url", "/flash/perchframe-kiosk.apk").trim();
                        String sha = meta.optString("sha256", "").trim().toLowerCase();
                        String candidate = rel.startsWith("/") ? (origin + rel) : rel;
                        if (!ver.isEmpty() && act.isSameOriginAsSaved(candidate)) {
                            localTag = ver;
                            localUrl = candidate;
                            localSha256 = sha;
                        }
                    }
                } catch (Exception ignored) {
                } finally {
                    if (lconn != null) lconn.disconnect();
                }
            }

            // 2. Check GitHub Releases only if the paired server did not serve an embedded APK.
            if (localUrl.isEmpty()) {
                HttpURLConnection conn = null;
                try {
                    URL u = new URL("https://api.github.com/repos/ahze/perchframe/releases/latest");
                    conn = (HttpURLConnection) u.openConnection();
                    conn.setConnectTimeout(5000);
                    conn.setReadTimeout(5000);
                    conn.setRequestProperty("Accept", "application/vnd.github+json");
                    conn.setRequestProperty("User-Agent", "PerchFrame-Kiosk/" + act.getAppVersion());
                    int code = conn.getResponseCode();
                    if (code == 200) {
                        JSONObject rel = new JSONObject(readBody(conn));
                        String tag = rel.optString("tag_name", "latest").trim();
                        JSONArray assets = rel.optJSONArray("assets");
                        if (assets != null) {
                            for (int i = 0; i < assets.length(); i++) {
                                JSONObject a = assets.optJSONObject(i);
                                if (a != null && "perchframe-kiosk.apk".equals(a.optString("name"))) {
                                    String dl = a.optString("browser_download_url", "").trim();
                                    String digest = a.optString("digest", "").trim().toLowerCase();
                                    if (digest.startsWith("sha256:")) {
                                        digest = digest.substring(7);
                                    } else {
                                        digest = "";
                                    }
                                    if (!dl.isEmpty()) {
                                        ghTag = tag;
                                        ghUrl = dl;
                                        ghSha256 = digest;
                                    }
                                    break;
                                }
                            }
                        }
                    } else if (code == 404) {
                        ghErr = "No tagged release published on GitHub yet.";
                    } else {
                        ghErr = "GitHub returned HTTP " + code;
                    }
                } catch (Exception e) {
                    ghErr = "Update check failed: " + e.getMessage();
                } finally {
                    if (conn != null) conn.disconnect();
                }
            }

            if (!localUrl.isEmpty()) {
                act.onUpdateCheckResult(localTag, localUrl, localSha256, "PerchFrame Server", null);
                return;
            }
            if (!ghUrl.isEmpty()) {
                act.onUpdateCheckResult(ghTag, ghUrl, ghSha256, "GitHub Releases", null);
                return;
            }
            act.onUpdateCheckResult(null, null, null, null, ghErr != null ? ghErr : "No app update available yet.");
        }
    }

    private static class ApkInstallThread extends Thread {
        private final MainActivity act;
        private final String apkUrl;
        private final String expectedSha256;
        ApkInstallThread(MainActivity act, String apkUrl, String expectedSha256) {
            this.act = act;
            this.apkUrl = apkUrl;
            this.expectedSha256 = expectedSha256 != null ? expectedSha256.trim().toLowerCase() : "";
        }

        private static String bytesToHex(byte[] bytes) {
            StringBuilder sb = new StringBuilder(bytes.length * 2);
            for (byte b : bytes) {
                sb.append(String.format("%02x", b & 0xff));
            }
            return sb.toString();
        }

        @Override
        public void run() {
            HttpURLConnection conn = null;
            PackageInstaller.Session session = null;
            try {
                boolean trustedGithub = apkUrl != null && apkUrl.startsWith("https://github.com/ahze/perchframe/releases/download/");
                boolean trustedServer = apkUrl != null && act.isSameOriginAsSaved(apkUrl);
                if (!trustedGithub && !trustedServer) {
                    act.onUpdateCheckResult(null, null, null, null, "Blocked untrusted update URL.");
                    return;
                }
                URL u = new URL(apkUrl);
                conn = (HttpURLConnection) u.openConnection();
                act.configurePrivateLanTlsIfNeeded(conn, apkUrl);
                conn.setInstanceFollowRedirects(true);
                conn.setConnectTimeout(8000);
                conn.setReadTimeout(25000);
                conn.setRequestProperty("User-Agent", "PerchFrame-Kiosk/" + act.getAppVersion());
                if (conn.getResponseCode() != 200) {
                    act.onUpdateCheckResult(null, null, null, null, "APK download failed (HTTP " + conn.getResponseCode() + ")");
                    return;
                }
                PackageInstaller pi = act.getPackageManager().getPackageInstaller();
                PackageInstaller.SessionParams params = new PackageInstaller.SessionParams(
                    PackageInstaller.SessionParams.MODE_FULL_INSTALL);
                int sessionId = pi.createSession(params);
                session = pi.openSession(sessionId);
                OutputStream out = session.openWrite("perchframe-kiosk.apk", 0, -1);
                InputStream in = conn.getInputStream();
                MessageDigest md = MessageDigest.getInstance("SHA-256");
                byte[] buf = new byte[16384];
                int n;
                while ((n = in.read(buf)) > 0) {
                    md.update(buf, 0, n);
                    out.write(buf, 0, n);
                }
                session.fsync(out);
                out.close();
                in.close();

                String gotSha = bytesToHex(md.digest());
                if (!expectedSha256.isEmpty() && !expectedSha256.equals(gotSha)) {
                    session.abandon();
                    session = null;
                    act.onUpdateCheckResult(null, null, null, null, "APK checksum mismatch — update aborted.");
                    return;
                }

                String token = UUID.randomUUID().toString();
                act.activeInstallToken = token;
                Intent callback = new Intent(act, MainActivity.class);
                callback.setPackage(act.getPackageName());
                callback.putExtra("pf_install_token", token);
                int flags = Build.VERSION.SDK_INT >= 31
                    ? PendingIntent.FLAG_UPDATE_CURRENT | PendingIntent.FLAG_MUTABLE
                    : PendingIntent.FLAG_UPDATE_CURRENT;
                PendingIntent piIntent = PendingIntent.getActivity(act, sessionId, callback, flags);
                act.emitOtaStatus("APK verified (SHA-256 OK) — tap Update on Android's system dialog on the frame.");
                session.commit(piIntent.getIntentSender());
                session.close();
                session = null;
            } catch (Exception e) {
                act.activeInstallToken = null;
                if (session != null) {
                    try { session.abandon(); } catch (Exception ignored) {}
                }
                act.onUpdateCheckResult(null, null, null, null, "Install failed: " + e.getMessage());
            } finally {
                if (conn != null) conn.disconnect();
            }
        }
    }
}
