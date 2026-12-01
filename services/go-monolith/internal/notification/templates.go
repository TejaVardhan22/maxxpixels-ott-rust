package notification

import (
	"fmt"
	"strings"
)

func EmailLayout(title, preheader, content string) string {
	return fmt.Sprintf(`<!doctype html><html><head><meta charset="UTF-8"><meta name="viewport" content="width=device-width,initial-scale=1"><title>%s</title></head>
<body style="margin:0;padding:0;background:#0a0b0e;font-family:Arial,Helvetica,sans-serif;color:#e5e7eb;">
<div style="display:none;max-height:0;overflow:hidden;">%s</div>
<table width="100%%" cellpadding="0" cellspacing="0" style="background:#0a0b0e;padding:24px 12px;"><tr><td align="center">
<table width="100%%" cellpadding="0" cellspacing="0" style="max-width:640px;background:#12151c;border:1px solid #1e2230;border-radius:16px;overflow:hidden;">
<tr><td style="padding:28px 28px 20px;background:linear-gradient(135deg,#1a4cd8 0%%,#c725a3 100%%);color:#fff;">
  <div style="font-size:24px;font-weight:800;letter-spacing:.3px;">MaxxPixels</div>
  <div style="font-size:13px;opacity:.9;margin-top:4px;">Premium OTT Streaming Platform</div>
</td></tr>
<tr><td style="padding:28px;color:#e5e7eb;font-size:15px;line-height:1.7;">%s</td></tr>
<tr><td style="padding:20px 28px;border-top:1px solid #1e2230;color:#9ca3af;font-size:12px;line-height:1.6;">
  Need help? Contact <a href="mailto:support@maxxpixels.com" style="color:#93c5fd;text-decoration:none;">support@maxxpixels.com</a><br>
  &copy; MaxxPixels. All rights reserved.
</td></tr>
</table>
</td></tr></table></body></html>`, escapeHTML(title), escapeHTML(preheader), content)
}

func escapeHTML(s string) string {
	r := strings.NewReplacer("&","&amp;","<","&lt;",">","&gt;","\"","&quot;","'","&#39;")
	return r.Replace(s)
}

func btn(label, url string) string {
	return fmt.Sprintf(`<p style="margin:24px 0;"><a href="%s" style="display:inline-block;background:linear-gradient(135deg,#1a4cd8 0%%,#c725a3 100%%);color:#fff;text-decoration:none;padding:12px 20px;border-radius:10px;font-weight:700;">%s</a></p>`, url, escapeHTML(label))
}

func kv(label, value string) string {
	return fmt.Sprintf(`<tr><td style="padding:8px 0;color:#9ca3af;width:180px;vertical-align:top;">%s</td><td style="padding:8px 0;color:#f3f4f6;font-weight:600;">%s</td></tr>`, escapeHTML(label), escapeHTML(value))
}

func ProducerOnboardEmail(studioName, email, password, loginURL string) (string, string) {
	subject := "Your MaxxPixels Producer Login Details"
	content := fmt.Sprintf(`
<h2 style="margin:0 0 12px;color:#fff;font-size:22px;">Welcome to MaxxPixels Producer Portal</h2>
<p style="margin:0 0 16px;color:#cbd5e1;">Your producer account for <b style="color:#fff;">%s</b> has been created. Use the credentials below to sign in.</p>
<table width="100%%" cellpadding="0" cellspacing="0" style="background:#0b1220;border:1px solid #243041;border-radius:12px;padding:16px 18px;margin:16px 0;">%s%s%s</table>
%s
<p style="margin:16px 0 0;color:#fbbf24;font-size:13px;">For security, please change your password after first login.</p>
`, escapeHTML(studioName), kv("Login Email", email), kv("Password", password), kv("Studio", studioName), btn("Login to Producer Portal", loginURL))
	return subject, EmailLayout(subject, "Your producer account is ready", content)
}

func ProducerPasswordResetEmail(email, password, loginURL string) (string, string) {
	subject := "Your MaxxPixels Producer Password Was Reset"
	content := fmt.Sprintf(`
<h2 style="margin:0 0 12px;color:#fff;font-size:22px;">Password Reset</h2>
<p style="margin:0 0 16px;color:#cbd5e1;">Your producer account password has been reset by an administrator.</p>
<table width="100%%" cellpadding="0" cellspacing="0" style="background:#0b1220;border:1px solid #243041;border-radius:12px;padding:16px 18px;margin:16px 0;">%s%s</table>
%s
`, kv("Login Email", email), kv("New Password", password), btn("Login to Producer Portal", loginURL))
	return subject, EmailLayout(subject, "Your producer password has been reset", content)
}

func PaymentConfirmedEmail(name, plan, amount, txnID, date string) (string, string) {
	subject := "Payment Confirmed - MaxxPixels"
	content := fmt.Sprintf(`
<h2 style="margin:0 0 12px;color:#fff;font-size:22px;">Payment Confirmed</h2>
<p style="margin:0 0 16px;color:#cbd5e1;">Hi %s, your payment was successful. Thank you for subscribing to MaxxPixels.</p>
<table width="100%%" cellpadding="0" cellspacing="0" style="background:#0b1220;border:1px solid #243041;border-radius:12px;padding:16px 18px;margin:16px 0;">%s%s%s%s</table>
`, escapeHTML(name), kv("Plan", plan), kv("Amount", amount), kv("Transaction ID", txnID), kv("Date", date))
	return subject, EmailLayout(subject, "Your payment was successful", content)
}

func SubscriptionExpiryEmail(name, endDate, renewURL string) (string, string) {
	subject := "Your MaxxPixels Subscription Is Expiring Soon"
	content := fmt.Sprintf(`
<h2 style="margin:0 0 12px;color:#fff;font-size:22px;">Subscription Expiring Soon</h2>
<p style="margin:0 0 16px;color:#cbd5e1;">Hi %s, your subscription is expiring on <b style="color:#fff;">%s</b>. Renew to keep enjoying uninterrupted streaming.</p>
%s
`, escapeHTML(name), escapeHTML(endDate), btn("Renew Subscription", renewURL))
	return subject, EmailLayout(subject, "Your subscription is expiring soon", content)
}

func ContentPublishedEmail(contentTitle string) (string, string) {
	subject := "Your Content Is Published on MaxxPixels"
	content := fmt.Sprintf(`
<h2 style="margin:0 0 12px;color:#fff;font-size:22px;">Content Published</h2>
<p style="margin:0 0 16px;color:#cbd5e1;">Your content <b style="color:#fff;">%s</b> has been published on MaxxPixels.</p>
<p style="margin:0;color:#cbd5e1;">You can track unique views, total views, watch hours, and ad performance in your Producer Dashboard.</p>
`, escapeHTML(contentTitle))
	return subject, EmailLayout(subject, "Your content is live", content)
}
