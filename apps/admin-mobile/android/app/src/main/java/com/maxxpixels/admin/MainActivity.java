package com.maxxpixels.admin;

import android.app.Activity;
import android.app.AlertDialog;
import android.content.Intent;
import android.graphics.Color;
import android.net.Uri;
import android.net.http.SslError;
import android.os.Build;
import android.os.Bundle;
import android.print.PrintManager;
import android.print.PrintJob;
import android.view.Gravity;
import android.view.View;
import android.view.WindowInsets;
import android.view.WindowManager;
import android.webkit.CookieManager;
import android.webkit.RenderProcessGoneDetail;
import android.webkit.SslErrorHandler;
import android.webkit.URLUtil;
import android.webkit.ValueCallback;
import android.webkit.WebChromeClient;
import android.webkit.WebResourceError;
import android.webkit.WebResourceRequest;
import android.webkit.WebResourceResponse;
import android.webkit.WebSettings;
import android.webkit.WebView;
import android.webkit.WebViewClient;
import android.widget.Button;
import android.widget.FrameLayout;
import android.widget.LinearLayout;
import android.widget.PopupMenu;
import android.widget.ProgressBar;
import android.widget.TextView;
import android.widget.Toast;
import androidx.webkit.JavaScriptReplyProxy;
import androidx.webkit.WebViewCompat;
import androidx.webkit.WebViewFeature;
import org.json.JSONObject;

import java.io.InputStream;
import java.io.OutputStream;
import java.net.HttpURLConnection;
import java.net.URL;
import java.util.Collections;
import java.util.concurrent.ExecutorService;
import java.util.concurrent.Executors;

public final class MainActivity extends Activity {
    private static final String ORIGIN = "https://admin.maxxpixels.com";
    private static final String HOME = ORIGIN + "/admin/dashboard";
    private static final int PICK_UPLOAD = 101, PICK_SAVE = 102;
    private static final int MAX_BLOB = 16 * 1024 * 1024;
    private final ExecutorService io = Executors.newSingleThreadExecutor();
    private WebView web, printWeb;
    private PrintJob printJob;
    private FrameLayout content;
    private ProgressBar progress;
    private LinearLayout errorPanel;
    private TextView errorText;
    private ValueCallback<Uri[]> uploadCallback;
    private SaveRequest pendingSave;
    private String lastAdminUrl = HOME;
    private boolean saving, active = true;

    private static boolean trusted(Uri uri) {
        return uri != null && "https".equalsIgnoreCase(uri.getScheme())
                && "admin.maxxpixels.com".equalsIgnoreCase(uri.getHost())
                && (uri.getPort() == -1 || uri.getPort() == 443)
                && uri.getUserInfo() == null;
    }

    @Override public void onCreate(Bundle state) {
        super.onCreate(state);
        getWindow().addFlags(WindowManager.LayoutParams.FLAG_SECURE);
        if (Build.VERSION.SDK_INT >= 30) getWindow().setDecorFitsSystemWindows(false);
        getWindow().setStatusBarColor(Color.rgb(18,21,28));
        getWindow().setNavigationBarColor(Color.rgb(10,11,14));
        WebView.setWebContentsDebuggingEnabled(false);
        LinearLayout root = new LinearLayout(this);
        root.setOrientation(LinearLayout.VERTICAL);
        root.setBackgroundColor(Color.rgb(10,11,14));
        root.setOnApplyWindowInsetsListener((view, insets) -> {
            if (Build.VERSION.SDK_INT >= 30) {
                android.graphics.Insets bars = insets.getInsets(WindowInsets.Type.systemBars() | WindowInsets.Type.displayCutout());
                android.graphics.Insets ime = insets.getInsets(WindowInsets.Type.ime());
                view.setPadding(bars.left, bars.top, bars.right, Math.max(bars.bottom, ime.bottom));
            }
            return insets;
        });
        LinearLayout toolbar = new LinearLayout(this);
        toolbar.setGravity(Gravity.CENTER_VERTICAL);
        toolbar.setPadding(dp(4),0,dp(4),0);
        toolbar.setBackgroundColor(Color.rgb(18,21,28));
        root.addView(toolbar, new LinearLayout.LayoutParams(-1,dp(48)));
        Button back = control("‹", "Back");
        toolbar.addView(back, new LinearLayout.LayoutParams(dp(48),-1));
        back.setOnClickListener(v -> goBack());
        TextView title = new TextView(this);
        title.setText("MaxxPixels Admin");
        title.setTextColor(Color.WHITE); title.setTextSize(16);
        title.setSingleLine(true);
        title.setEllipsize(android.text.TextUtils.TruncateAt.END);
        title.setTypeface(null, android.graphics.Typeface.BOLD);
        toolbar.addView(title, new LinearLayout.LayoutParams(0,-2,1));
        Button reload = control("↻", "Refresh current page");
        toolbar.addView(reload,new LinearLayout.LayoutParams(dp(48),-1));
        reload.setOnClickListener(v -> reloadPage());
        Button menu = control("⋮", "More options");
        toolbar.addView(menu,new LinearLayout.LayoutParams(dp(48),-1));
        menu.setOnClickListener(v -> {
            PopupMenu popup = new PopupMenu(this,menu);
            popup.getMenu().add("Dashboard");
            popup.getMenu().add("Open Admin in browser");
            popup.setOnMenuItemClickListener(item -> {
                if ("Dashboard".contentEquals(item.getTitle())) web.loadUrl(HOME);
                else openBrowser(Uri.parse(lastAdminUrl));
                return true;
            });
            popup.show();
        });
        progress = new ProgressBar(this, null, android.R.attr.progressBarStyleHorizontal);
        progress.setMax(100); progress.setVisibility(View.GONE);
        root.addView(progress,new LinearLayout.LayoutParams(-1,dp(3)));
        content = new FrameLayout(this);
        root.addView(content,new LinearLayout.LayoutParams(-1,0,1));
        setContentView(root);
        root.requestApplyInsets();
        createWebView();
        buildErrorPanel();
        // Persist only WebView history and normal site cookies, never native credentials.
        if (state == null || web.restoreState(state) == null ||
                !trusted(Uri.parse(web.getUrl() == null ? "" : web.getUrl()))) web.loadUrl(HOME);
    }

    private int dp(int n) { return Math.round(getResources().getDisplayMetrics().density*n); }
    private Button control(String value, String label) {
        Button b = new Button(this, null, android.R.attr.borderlessButtonStyle);
        b.setText(value); b.setContentDescription(label); b.setTextSize(25);
        b.setTextColor(Color.WHITE); b.setMinWidth(0); b.setMinimumWidth(0);
        b.setPadding(0,0,0,0); b.setAllCaps(false); return b;
    }

    private void createWebView() {
        web = new WebView(this);
        web.setBackgroundColor(Color.rgb(10,11,14));
        WebSettings settings = web.getSettings();
        settings.setJavaScriptEnabled(true);
        settings.setDomStorageEnabled(true);
        settings.setAllowFileAccess(false);
        settings.setAllowContentAccess(false);
        settings.setMixedContentMode(WebSettings.MIXED_CONTENT_NEVER_ALLOW);
        settings.setSafeBrowsingEnabled(true);
        settings.setMediaPlaybackRequiresUserGesture(true);
        settings.setSupportMultipleWindows(true);
        settings.setJavaScriptCanOpenWindowsAutomatically(false);
        settings.setUseWideViewPort(true);
        settings.setLoadWithOverviewMode(false);
        CookieManager.getInstance().setAcceptCookie(true);
        CookieManager.getInstance().setAcceptThirdPartyCookies(web,false);
        web.setWebViewClient(new WebViewClient() {
            @Override public boolean shouldOverrideUrlLoading(WebView view, WebResourceRequest request) {
                if (!request.isForMainFrame()) return false;
                Uri uri = request.getUrl();
                if (trusted(uri)) return false;
                if (request.hasGesture() && "https".equalsIgnoreCase(uri.getScheme())) openBrowser(uri);
                else toast("External navigation blocked. Open Admin in your browser if needed.");
                return true;
            }
            @Override public void onPageStarted(WebView view, String url, android.graphics.Bitmap icon) {
                if (!trusted(Uri.parse(url))) { view.stopLoading(); return; }
                lastAdminUrl = url; hideError(); progress.setVisibility(View.VISIBLE);
            }
            @Override public void onPageFinished(WebView view, String url) {
                progress.setVisibility(View.GONE);
                CookieManager.getInstance().flush();
            }
            @Override public void onReceivedError(WebView view, WebResourceRequest req, WebResourceError err) {
                if (req.isForMainFrame()) showError("The admin console could not be reached. Check your connection and retry.");
            }
            @Override public void onReceivedHttpError(WebView view, WebResourceRequest req, WebResourceResponse res) {
                if (req.isForMainFrame() && res.getStatusCode() >= 500) showError("The admin service is temporarily unavailable.");
            }
            @Override public void onReceivedSslError(WebView view, SslErrorHandler handler, SslError error) {
                handler.cancel(); showError("Secure connection failed. The app will not bypass certificate errors.");
            }
            @Override public boolean onRenderProcessGone(WebView view, RenderProcessGoneDetail detail) {
                content.removeView(view); view.destroy();
                createWebView(); showError("The web console stopped. Retry to reopen it.");
                return true;
            }
        });
        web.setWebChromeClient(new WebChromeClient() {
            @Override public void onProgressChanged(WebView view, int newProgress) {
                progress.setProgress(newProgress);
                progress.setVisibility(newProgress >= 100 ? View.GONE : View.VISIBLE);
            }
            @Override public boolean onShowFileChooser(WebView view, ValueCallback<Uri[]> callback, FileChooserParams params) {
                if (!trusted(Uri.parse(view.getUrl() == null ? "" : view.getUrl()))) return false;
                if (uploadCallback != null) uploadCallback.onReceiveValue(null);
                uploadCallback = callback;
                try {
                    Intent intent = params.createIntent();
                    intent.addCategory(Intent.CATEGORY_OPENABLE);
                    startActivityForResult(intent,PICK_UPLOAD);
                } catch (Exception e) { uploadCallback.onReceiveValue(null); uploadCallback=null; toast("No file picker is available."); }
                return true;
            }
            @Override public boolean onCreateWindow(WebView view, boolean dialog, boolean gesture, android.os.Message result) {
                if (!gesture) return false;
                // Do not put OAuth into an embedded user-agent or move its state cookie.
                // Browser-only tasks must start afresh in that browser.
                new AlertDialog.Builder(MainActivity.this).setTitle("Open in browser")
                    .setMessage("This action opens a new browser window. Continue in your browser from the current Admin page.")
                    .setPositiveButton("Open browser",(d,w)->openBrowser(Uri.parse(lastAdminUrl)))
                    .setNegativeButton("Cancel",null).show();
                return false;
            }
        });
        web.setDownloadListener((url,userAgent,disposition,mime,length) -> {
            Uri uri = Uri.parse(url);
            if (!trusted(uri)) { toast("This download must be started in the browser."); return; }
            startSave(new SaveRequest(URLUtil.guessFileName(url,disposition,mime),mime,null,url,null));
        });
        // Scoped to the exact Admin HTTPS origin; messages from frames are rejected.
        if (WebViewFeature.isFeatureSupported(WebViewFeature.WEB_MESSAGE_LISTENER)) {
            WebViewCompat.addWebMessageListener(web,"MaxxAdminNative",Collections.singleton(ORIGIN),
                (view,message,origin,isMainFrame,reply) -> {
                    if (isMainFrame && trusted(origin) && trusted(Uri.parse(view.getUrl() == null ? "" : view.getUrl())))
                        try { handleMessage(message.getData(),reply); } catch (RuntimeException ignored) { respond(reply,false,"Unsupported message"); }
                });
        }
        content.addView(web,0,new FrameLayout.LayoutParams(-1,-1));
    }

    private void handleMessage(String raw, JavaScriptReplyProxy reply) {
        if (raw == null || raw.length() > (MAX_BLOB * 4L / 3 + 65536)) { respond(reply,false,"Export exceeds 16 MB. Use the browser."); return; }
        try {
            JSONObject msg = new JSONObject(raw);
            switch (msg.optString("action")) {
                case "save":
                    String mime = msg.optString("mime");
                    if (!mime.equals("text/csv") && !mime.equals("application/vnd.openxmlformats-officedocument.spreadsheetml.sheet"))
                        throw new IllegalArgumentException();
                    byte[] bytes = android.util.Base64.decode(msg.getString("data"),android.util.Base64.DEFAULT);
                    if (bytes.length > MAX_BLOB) { respond(reply,false,"Export exceeds 16 MB. Use the browser."); return; }
                    startSave(new SaveRequest(msg.getString("name"),mime,bytes,null,reply)); break;
                case "openBrowser":
                    openBrowser(Uri.parse(lastAdminUrl)); respond(reply,true,"Opened browser"); break;
                case "print":
                    String html = msg.getString("html");
                    if (html.length()>2_000_000) throw new IllegalArgumentException();
                    printHtml(html); respond(reply,true,"Opened print preview"); break;
                default: respond(reply,false,"Unsupported action");
            }
        } catch(Exception e) { respond(reply,false,"Invalid export request."); }
    }

    private void printHtml(String html) {
        if (printWeb != null) {
            if (printJob != null && (printJob.isCompleted() || printJob.isCancelled() || printJob.isFailed())) {
                printWeb.destroy(); printWeb = null; printJob = null;
            } else { toast("A print job is already open."); return; }
        }
        WebView printer = new WebView(this);
        printWeb = printer;
        printer.getSettings().setJavaScriptEnabled(false);
        printer.getSettings().setAllowFileAccess(false);
        printer.getSettings().setAllowContentAccess(false);
        printer.getSettings().setBlockNetworkLoads(true);
        printer.setWebViewClient(new WebViewClient() {
            @Override public void onPageFinished(WebView v,String url) {
                if (printWeb != printer) return;
                PrintManager manager = (PrintManager)getSystemService(PRINT_SERVICE);
                if (manager != null) printJob = manager.print("MaxxPixels Analytics",printer.createPrintDocumentAdapter("MaxxPixels Analytics"),null);
                else toast("Print service not available.");
            }
        });
        printer.loadDataWithBaseURL(null,html,"text/html","UTF-8",null);
    }

    private static class SaveRequest {
        final String name,mime,url; final byte[] bytes; final JavaScriptReplyProxy reply;
        SaveRequest(String name,String mime,byte[] bytes,String url,JavaScriptReplyProxy reply) {
            String safe = name == null ? "maxxpixels-export" : name.replaceAll("[^A-Za-z0-9._ -]","_");
            this.name = safe.trim().isEmpty() ? "maxxpixels-export" : safe.substring(0, Math.min(120,safe.length()));
            this.mime = mime == null || mime.trim().isEmpty() ? "application/octet-stream" : mime.split(";")[0];
            this.bytes=bytes; this.url=url; this.reply=reply;
        }
    }
    private void startSave(SaveRequest req) {
        if (pendingSave != null || saving) { respond(req.reply,false,"Another download is in progress."); toast("Another download is in progress."); return; }
        pendingSave=req;
        try {
            Intent picker = new Intent(Intent.ACTION_CREATE_DOCUMENT);
            picker.addCategory(Intent.CATEGORY_OPENABLE); picker.setType(req.mime);
            picker.putExtra(Intent.EXTRA_TITLE,req.name); startActivityForResult(picker,PICK_SAVE);
        } catch(Exception e) { pendingSave=null; respond(req.reply,false,"No document saver available."); }
    }
    @Override protected void onActivityResult(int request,int result,Intent data) {
        super.onActivityResult(request,result,data);
        if (request==PICK_UPLOAD) {
            ValueCallback<Uri[]> callback=uploadCallback; uploadCallback=null;
            if (callback!=null) {
                Uri[] selected=WebChromeClient.FileChooserParams.parseResult(result,data);
                if (selected!=null) for (Uri uri:selected) if (!"content".equals(uri.getScheme())) { selected=null; break; }
                callback.onReceiveValue(selected);
            }
        } else if (request==PICK_SAVE) {
            SaveRequest req=pendingSave; pendingSave=null;
            if (req==null) return;
            Uri destination=data==null?null:data.getData();
            if (result!=RESULT_OK || destination==null || !"content".equals(destination.getScheme())) { respond(req.reply,false,"Download cancelled."); return; }
            saving=true;
            io.execute(()->save(req,destination));
        }
    }
    private void save(SaveRequest req,Uri destination) {
        boolean ok=false;
        HttpURLConnection connection=null;
        try {
            if (req.bytes!=null) {
                try (OutputStream output=getContentResolver().openOutputStream(destination,"w")) {
                    if(output==null) throw new IllegalStateException();
                    output.write(req.bytes);
                }
            } else {
                if (!trusted(Uri.parse(req.url))) throw new IllegalArgumentException();
                connection=(HttpURLConnection)new URL(req.url).openConnection();
                connection.setInstanceFollowRedirects(false);
                connection.setConnectTimeout(20000); connection.setReadTimeout(60000);
                String cookies=CookieManager.getInstance().getCookie(req.url);
                if(cookies!=null) connection.setRequestProperty("Cookie",cookies);
                if(connection.getResponseCode()<200 || connection.getResponseCode()>=300) throw new IllegalStateException();
                try(InputStream input=connection.getInputStream(); OutputStream output=getContentResolver().openOutputStream(destination,"w")) {
                    if(output==null) throw new IllegalStateException();
                    byte[] buffer=new byte[32768]; int count;
                    while((count=input.read(buffer))!=-1) output.write(buffer,0,count);
                }
            }
            ok=true;
        } catch(Exception ignored) {
            // The user may retry after authentication/network failure. Never log cookies or exports.
        } finally {
            if(connection!=null) connection.disconnect();
            final boolean success=ok;
            runOnUiThread(()->{saving=false; if(active){toast(success?"Export saved":"Download failed. Check your session or retry in browser.");respond(req.reply,success,success?"Export saved":"Download failed");}});
        }
    }

    private void respond(JavaScriptReplyProxy reply, boolean ok,String message) {
        if(reply==null) return;
        try { reply.postMessage(new JSONObject().put("ok",ok).put("message",message).toString()); }
        catch(Exception ignored) {}
    }
    private void buildErrorPanel() {
        errorPanel = new LinearLayout(this);
        errorPanel.setOrientation(LinearLayout.VERTICAL); errorPanel.setGravity(Gravity.CENTER);
        errorPanel.setPadding(dp(24),dp(24),dp(24),dp(24)); errorPanel.setBackgroundColor(Color.rgb(10,11,14));
        errorText=new TextView(this); errorText.setTextColor(Color.WHITE); errorText.setTextSize(18); errorText.setGravity(Gravity.CENTER);
        errorPanel.addView(errorText,new LinearLayout.LayoutParams(-1,-2));
        Button retry=new Button(this); retry.setText("Retry"); retry.setOnClickListener(v->reloadPage()); errorPanel.addView(retry);
        content.addView(errorPanel,new FrameLayout.LayoutParams(-1,-1)); hideError();
    }
    private void showError(String message) { if(errorPanel!=null){errorText.setText(message);errorPanel.setVisibility(View.VISIBLE);} progress.setVisibility(View.GONE); }
    private void hideError() { if(errorPanel!=null)errorPanel.setVisibility(View.GONE); }
    private void reloadPage() { hideError(); if (web.getUrl()==null) web.loadUrl(lastAdminUrl); else web.reload(); }
    private void openBrowser(Uri uri) {
        if(uri==null || !"https".equalsIgnoreCase(uri.getScheme())) return;
        try { startActivity(new Intent(Intent.ACTION_VIEW,uri)); } catch(Exception e) { toast("No browser is available."); }
    }
    private void goBack() { if(web.canGoBack()) web.goBack(); else if(!HOME.equals(web.getUrl())) web.loadUrl(HOME); else finish(); }
    @Override public void onBackPressed() { goBack(); }
    @Override protected void onSaveInstanceState(Bundle out) { super.onSaveInstanceState(out); if(web!=null)web.saveState(out); }
    @Override protected void onPause() { super.onPause(); CookieManager.getInstance().flush(); if(web!=null)web.onPause(); }
    @Override protected void onResume() { super.onResume(); if(web!=null)web.onResume(); }
    @Override protected void onDestroy() {
        active=false; if(uploadCallback!=null) uploadCallback.onReceiveValue(null);
        if(web!=null){content.removeView(web);web.destroy();}
        if(printWeb!=null)printWeb.destroy();
        io.shutdownNow(); super.onDestroy();
    }
    private void toast(String s) { Toast.makeText(this,s,Toast.LENGTH_LONG).show(); }
}
