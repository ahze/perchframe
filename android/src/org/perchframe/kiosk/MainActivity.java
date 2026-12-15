package org.perchframe.kiosk;

import android.annotation.SuppressLint;
import android.app.Activity;
import android.app.AlertDialog;
import android.app.PendingIntent;
import android.content.Context;
import android.content.Intent;
import android.content.SharedPreferences;
import android.content.pm.PackageInstaller;
import android.graphics.Color;
import android.graphics.PixelFormat;
import android.graphics.drawable.GradientDrawable;
import android.media.AudioManager;
import android.net.Uri;
import android.net.nsd.NsdManager;
import android.net.nsd.NsdServiceInfo;
import android.os.Build;
import android.os.Bundle;
import android.os.Handler;
import android.os.Looper;
import android.os.PowerManager;
import android.provider.Settings;
import android.text.InputType;
import android.view.Gravity;
import android.view.MotionEvent;
import android.view.View;
import android.view.WindowManager;
import android.webkit.JavascriptInterface;
import android.webkit.WebChromeClient;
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
import java.io.InputStream;
import java.io.InputStreamReader;
import java.io.OutputStream;
import java.net.HttpURLConnection;
import java.net.Inet4Address;
import java.net.InetAddress;
import java.net.NetworkInterface;
import java.net.URL;
import java.util.Enumeration;
import org.json.JSONArray;
import org.json.JSONObject;

public class MainActivity extends Activity {
    private static final String PREFS = "perchframe_kiosk";
    private static final String KEY_URL = "server_url";
    private static final String KEY_HIDE_GEAR = "hide_gear";
    private static final String MDNS_TYPE = "_perchframe._tcp.";

    private WebView webView;
    private TextView gearBtn;
    private View returnOverlay;
    private final Handler handler = new Handler(Looper.getMainLooper());
    private int cornerTaps = 0;
    private long lastCornerTapMs = 0;

    private NsdManager nsdManager;
    private DiscoveryListenerImpl discoveryListener;
    private AlertDialog discoveryDialog;

    @SuppressLint("SetJavaScriptEnabled")
    @Override
    protected void onCreate(Bundle savedInstanceState) {
        super.onCreate(savedInstanceState);
        applyImmersiveMode();
        getWindow().addFlags(WindowManager.LayoutParams.FLAG_KEEP_SCREEN_ON);

        webView = new WebView(this);
        webView.setBackgroundColor(0xFF0C0F10);
        WebSettings ws = webView.getSettings();
        ws.setJavaScriptEnabled(true);
        ws.setDomStorageEnabled(true);
        ws.setMediaPlaybackRequiresUserGesture(false);
        ws.setUseWideViewPort(true);
        ws.setLoadWithOverviewMode(true);
        ws.setCacheMode(WebSettings.LOAD_DEFAULT);

        webView.addJavascriptInterface(new NativeBridge(this), "PerchFrameNative");
        webView.setWebChromeClient(new WebChromeClient());
        webView.setWebViewClient(new KioskWebViewClient(this));

        FrameLayout root = new FrameLayout(this);
        root.setBackgroundColor(0xFF0C0F10);
        root.addView(webView, new FrameLayout.LayoutParams(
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
        handleIntentUrl(getIntent());

        String url = getSavedUrl();
        if (url == null || url.isEmpty()) {
            startMdnsDiscovery(true);
        } else {
            webView.loadUrl(url);
        }
    }

    @Override
    protected void onResume() {
        super.onResume();
        hideReturnOverlay();
        applyImmersiveMode();
    }

    @Override
    protected void onDestroy() {
        hideReturnOverlay();
        stopMdnsDiscovery();
        super.onDestroy();
    }

    @Override
    protected void onNewIntent(Intent intent) {
        super.onNewIntent(intent);
        setIntent(intent);
        if (intent != null && intent.hasExtra(PackageInstaller.EXTRA_STATUS)) {
            int status = intent.getIntExtra(PackageInstaller.EXTRA_STATUS, PackageInstaller.STATUS_FAILURE);
            if (status == PackageInstaller.STATUS_PENDING_USER_ACTION) {
                Intent confirm = intent.getParcelableExtra(Intent.EXTRA_INTENT);
                if (confirm != null) {
                    startActivity(confirm);
                }
                return;
            } else if (status == PackageInstaller.STATUS_SUCCESS) {
                Toast.makeText(this, "PerchFrame updated", Toast.LENGTH_SHORT).show();
                return;
            } else if (status != PackageInstaller.STATUS_FAILURE_ABORTED) {
                String msg = intent.getStringExtra(PackageInstaller.EXTRA_STATUS_MESSAGE);
                Toast.makeText(this, "Update failed" + (msg != null ? ": " + msg : ""), Toast.LENGTH_LONG).show();
                return;
            }
        }
        if (handleIntentUrl(intent)) {
            String url = getSavedUrl();
            if (url != null && !url.isEmpty()) {
                webView.loadUrl(url);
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
            return s.getPort() == t.getPort();
        } catch (Exception ignored) {
            return false;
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
        decor.setSystemUiVisibility(
            View.SYSTEM_UI_FLAG_IMMERSIVE_STICKY
                | View.SYSTEM_UI_FLAG_LAYOUT_STABLE
                | View.SYSTEM_UI_FLAG_LAYOUT_HIDE_NAVIGATION
                | View.SYSTEM_UI_FLAG_LAYOUT_FULLSCREEN
                | View.SYSTEM_UI_FLAG_HIDE_NAVIGATION
                | View.SYSTEM_UI_FLAG_FULLSCREEN
        );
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

            String[] items = canWrite
                ? new String[] {
                    "Find PerchFrame on Network (mDNS)",
                    "Change Server URL",
                    "Reload Page",
                    gearLabel,
                    "Check for App Update",
                    "Wi-Fi Settings",
                    "Android System Settings"
                }
                : new String[] {
                    "Find PerchFrame on Network (mDNS)",
                    "Change Server URL",
                    "Reload Page",
                    gearLabel,
                    "Check for App Update",
                    "Grant Backlight Permission",
                    "Wi-Fi Settings",
                    "Android System Settings"
                };

            new AlertDialog.Builder(this)
                .setTitle("PerchFrame \u00b7 " + getDeviceIP())
                .setItems(items, (d, which) -> {
                    String choice = items[which];
                    if (choice.startsWith("Find PerchFrame")) {
                        startMdnsDiscovery(false);
                    } else if (choice.startsWith("Change Server")) {
                        promptForUrl();
                    } else if (choice.startsWith("Reload")) {
                        webView.reload();
                        applyImmersiveMode();
                    } else if (choice.startsWith("Hide Corner") || choice.startsWith("Show Corner")) {
                        setGearHidden(!gearHidden);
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
                        try {
                            showReturnOverlay();
                            startActivity(new Intent(Settings.ACTION_WIFI_SETTINGS));
                        } catch (Exception ignored) {
                        }
                    } else if (choice.startsWith("Android System")) {
                        try {
                            showReturnOverlay();
                            startActivity(new Intent(Settings.ACTION_SETTINGS));
                        } catch (Exception ignored) {
                        }
                    }
                })
                .setNegativeButton("Close", (d, w) -> applyImmersiveMode())
                .show();
        });
    }

    private void startMdnsDiscovery(final boolean autoConnectFirst) {
        runOnUiThread(() -> {
            stopMdnsDiscovery();
            discoveryDialog = new AlertDialog.Builder(this)
                .setTitle("Searching for PerchFrame...")
                .setMessage("Looking for PerchFrame servers on your Wi-Fi network (_perchframe._tcp)...")
                .setCancelable(true)
                .setPositiveButton("Enter URL Manually", (d, w) -> {
                    stopMdnsDiscovery();
                    promptForUrl();
                })
                .setNegativeButton("Cancel", (d, w) -> {
                    stopMdnsDiscovery();
                    applyImmersiveMode();
                })
                .show();

            try {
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
        try {
            if (nsdManager != null && discoveryListener != null) {
                nsdManager.stopServiceDiscovery(discoveryListener);
            }
        } catch (Exception ignored) {
        }
        discoveryListener = null;
        if (discoveryDialog != null && discoveryDialog.isShowing()) {
            try {
                discoveryDialog.dismiss();
            } catch (Exception ignored) {
            }
        }
        discoveryDialog = null;
    }

    private void onMdnsResolved(final String name, final String hostIp, final int port, final boolean autoConnect) {
        runOnUiThread(() -> {
            stopMdnsDiscovery();
            final String foundUrl = withFrameParam("http://" + hostIp + ":" + port);
            if (autoConnect) {
                saveUrl(foundUrl);
                webView.loadUrl(foundUrl);
                applyImmersiveMode();
                return;
            }
            new AlertDialog.Builder(this)
                .setTitle("Found PerchFrame")
                .setMessage(name + "\n" + foundUrl)
                .setPositiveButton("Connect", (d, w) -> {
                    saveUrl(foundUrl);
                    webView.loadUrl(foundUrl);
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
                        webView.loadUrl(next);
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

        DiscoveryListenerImpl(MainActivity act, boolean autoConnect) {
            this.act = act;
            this.autoConnect = autoConnect;
        }

        @Override public void onDiscoveryStarted(String regType) {}
        @Override public void onDiscoveryStopped(String serviceType) {}
        @Override
        public void onStartDiscoveryFailed(String serviceType, int errorCode) {
            act.runOnUiThread(() -> {
                act.stopMdnsDiscovery();
                act.promptForUrl();
            });
        }
        @Override public void onStopDiscoveryFailed(String serviceType, int errorCode) {}
        @Override public void onServiceLost(NsdServiceInfo service) {}

        @Override
        public void onServiceFound(NsdServiceInfo service) {
            if (service == null || act.nsdManager == null) return;
            try {
                act.nsdManager.resolveService(service, new ResolveListenerImpl(act, autoConnect));
            } catch (Exception ignored) {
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

        @Override public void onResolveFailed(NsdServiceInfo serviceInfo, int errorCode) {}

        @Override
        public void onServiceResolved(NsdServiceInfo serviceInfo) {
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

        private static final String DARK_RECONNECT_HTML =
            "<!doctype html><html><body style=\"margin:0;height:100vh;display:flex;align-items:center;"
            + "justify-content:center;background:#080c0b;color:#6b8078;font-family:sans-serif;font-size:16px;\">"
            + "Reconnecting to PerchFrame...</body></html>";

        private void scheduleReconnect(WebView view) {
            act.runOnUiThread(() -> {
                if (view != null) {
                    view.loadDataWithBaseURL(null, DARK_RECONNECT_HTML, "text/html", "utf-8", null);
                }
            });
            act.handler.removeCallbacksAndMessages(this);
            act.handler.postDelayed(() -> {
                String u = act.getSavedUrl();
                if (u != null && !u.isEmpty() && act.webView != null) {
                    act.webView.loadUrl(u);
                }
            }, 5000);
        }

        @Override
        public void onReceivedError(WebView view, WebResourceRequest request, WebResourceError error) {
            if (request != null && request.isForMainFrame()) {
                scheduleReconnect(view);
            }
        }

        @Override
        public void onReceivedHttpError(WebView view, WebResourceRequest request, WebResourceResponse errorResponse) {
            if (request != null && request.isForMainFrame() && errorResponse != null && errorResponse.getStatusCode() >= 400) {
                scheduleReconnect(view);
            }
        }
    }

    private static class NativeBridge {
        private final MainActivity act;

        NativeBridge(MainActivity act) {
            this.act = act;
        }

        @JavascriptInterface
        public String getInfo() {
            return "{\"app\":\"perchframe-kiosk\",\"version\":\"1.0.0\",\"device_id\":\"" + act.getFrameDeviceId() + "\"}";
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
            });
        }

        @JavascriptInterface
        @SuppressWarnings("deprecation")
        public void screenOn() {
            act.runOnUiThread(() -> {
                if (!verifyOriginOnUI()) return;
                try {
                    PowerManager pm = (PowerManager) act.getSystemService(Context.POWER_SERVICE);
                    if (pm != null) {
                        PowerManager.WakeLock wl = pm.newWakeLock(
                            PowerManager.FULL_WAKE_LOCK | PowerManager.ACQUIRE_CAUSES_WAKEUP | PowerManager.ON_AFTER_RELEASE,
                            "perchframe:wake"
                        );
                        wl.acquire(3000);
                    }
                } catch (Exception ignored) {
                }
                act.getWindow().addFlags(WindowManager.LayoutParams.FLAG_KEEP_SCREEN_ON);
                WindowManager.LayoutParams lp = act.getWindow().getAttributes();
                lp.screenBrightness = 200.0f / 255.0f;
                act.getWindow().setAttributes(lp);
                try {
                    if (Settings.System.canWrite(act)) {
                        Settings.System.putInt(act.getContentResolver(), Settings.System.SCREEN_OFF_TIMEOUT, 2147483647);
                        Settings.System.putInt(act.getContentResolver(), Settings.System.SCREEN_BRIGHTNESS, 200);
                    }
                } catch (Exception ignored) {
                }
                act.applyImmersiveMode();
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
        Toast.makeText(this, "Checking GitHub for PerchFrame updates...", Toast.LENGTH_SHORT).show();
        new UpdateCheckThread(this).start();
    }

    private void onUpdateCheckResult(final String tag, final String apkUrl, final String err) {
        runOnUiThread(() -> {
            if (err != null) {
                new AlertDialog.Builder(this)
                    .setTitle("App Update")
                    .setMessage(err)
                    .setPositiveButton("OK", (d, w) -> applyImmersiveMode())
                    .show();
                return;
            }
            new AlertDialog.Builder(this)
                .setTitle("PerchFrame " + tag + " Available")
                .setMessage("Download and install the latest PerchFrame Kiosk APK over Wi-Fi?")
                .setPositiveButton("Install Update", (d, w) -> {
                    showReturnOverlay();
                    Toast.makeText(this, "Downloading " + tag + "...", Toast.LENGTH_SHORT).show();
                    new ApkInstallThread(this, apkUrl).start();
                })
                .setNegativeButton("Later", (d, w) -> applyImmersiveMode())
                .show();
        });
    }

    private static class UpdateCheckThread extends Thread {
        private final MainActivity act;
        UpdateCheckThread(MainActivity act) { this.act = act; }

        @Override
        public void run() {
            HttpURLConnection conn = null;
            try {
                URL u = new URL("https://api.github.com/repos/ahze/perchframe/releases/latest");
                conn = (HttpURLConnection) u.openConnection();
                conn.setConnectTimeout(6000);
                conn.setReadTimeout(6000);
                conn.setRequestProperty("Accept", "application/vnd.github+json");
                conn.setRequestProperty("User-Agent", "PerchFrame-Kiosk");
                int code = conn.getResponseCode();
                if (code == 404) {
                    act.onUpdateCheckResult(null, null, "No tagged release published on GitHub yet.");
                    return;
                }
                if (code != 200) {
                    act.onUpdateCheckResult(null, null, "GitHub returned HTTP " + code);
                    return;
                }
                BufferedReader br = new BufferedReader(new InputStreamReader(conn.getInputStream(), "UTF-8"));
                StringBuilder sb = new StringBuilder();
                String line;
                while ((line = br.readLine()) != null) sb.append(line);
                br.close();
                JSONObject rel = new JSONObject(sb.toString());
                String tag = rel.optString("tag_name", "latest");
                JSONArray assets = rel.optJSONArray("assets");
                String apkUrl = "";
                if (assets != null) {
                    for (int i = 0; i < assets.length(); i++) {
                        JSONObject a = assets.optJSONObject(i);
                        if (a != null && "perchframe-kiosk.apk".equals(a.optString("name"))) {
                            apkUrl = a.optString("browser_download_url", "");
                            break;
                        }
                    }
                }
                if (apkUrl.isEmpty()) {
                    act.onUpdateCheckResult(null, null, "Release " + tag + " does not contain perchframe-kiosk.apk.");
                    return;
                }
                act.onUpdateCheckResult(tag, apkUrl, null);
            } catch (Exception e) {
                act.onUpdateCheckResult(null, null, "Update check failed: " + e.getMessage());
            } finally {
                if (conn != null) conn.disconnect();
            }
        }
    }

    private static class ApkInstallThread extends Thread {
        private final MainActivity act;
        private final String apkUrl;
        ApkInstallThread(MainActivity act, String apkUrl) { this.act = act; this.apkUrl = apkUrl; }

        @Override
        public void run() {
            HttpURLConnection conn = null;
            PackageInstaller.Session session = null;
            try {
                URL u = new URL(apkUrl);
                conn = (HttpURLConnection) u.openConnection();
                conn.setInstanceFollowRedirects(true);
                conn.setConnectTimeout(8000);
                conn.setReadTimeout(20000);
                if (conn.getResponseCode() != 200) {
                    act.onUpdateCheckResult(null, null, "APK download failed (HTTP " + conn.getResponseCode() + ")");
                    return;
                }
                PackageInstaller pi = act.getPackageManager().getPackageInstaller();
                PackageInstaller.SessionParams params = new PackageInstaller.SessionParams(
                    PackageInstaller.SessionParams.MODE_FULL_INSTALL);
                int sessionId = pi.createSession(params);
                session = pi.openSession(sessionId);
                OutputStream out = session.openWrite("perchframe-kiosk.apk", 0, -1);
                InputStream in = conn.getInputStream();
                byte[] buf = new byte[16384];
                int n;
                while ((n = in.read(buf)) > 0) {
                    out.write(buf, 0, n);
                }
                session.fsync(out);
                out.close();
                in.close();

                Intent callback = new Intent(act, MainActivity.class);
                int flags = Build.VERSION.SDK_INT >= 31
                    ? PendingIntent.FLAG_UPDATE_CURRENT | PendingIntent.FLAG_MUTABLE
                    : PendingIntent.FLAG_UPDATE_CURRENT;
                PendingIntent piIntent = PendingIntent.getActivity(act, sessionId, callback, flags);
                session.commit(piIntent.getIntentSender());
                session.close();
                session = null;
            } catch (Exception e) {
                if (session != null) {
                    try { session.abandon(); } catch (Exception ignored) {}
                }
                act.onUpdateCheckResult(null, null, "Install failed: " + e.getMessage());
            } finally {
                if (conn != null) conn.disconnect();
            }
        }
    }
}
