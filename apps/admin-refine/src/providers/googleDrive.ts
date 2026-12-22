import { authHeaders } from "./api";
import { isAdminMobile, openAdminInBrowser } from "./adminMobile";

export async function openGoogleDriveSignIn(): Promise<void> {
  if (isAdminMobile()) {
    await openAdminInBrowser();
    throw new Error("Continue Google Drive sign-in from Admin in your browser. Sign in there first if prompted.");
  }
  // Open during the click so popup blockers do not reject it after the fetch.
  const popup = window.open("about:blank", "_blank", "popup,width=600,height=700");
  if (!popup) throw new Error("Allow pop-ups for Admin, then try Google Drive sign-in again.");
  try {
    popup.opener = null;
    const response = await fetch("/api/gdrive/auth-url", {
      headers: authHeaders(),
      credentials: "same-origin",
    });
    const data = await response.json().catch(() => null);
    if (response.status === 401) throw new Error("Sign in to Admin again to connect Google Drive.");
    if (!response.ok || typeof data?.authUrl !== "string" || typeof data?.redirectUri !== "string") {
      throw new Error(data?.message || data?.error || "Could not start Google Drive sign-in.");
    }
    const redirect = new URL(data.redirectUri);
    if (redirect.origin !== window.location.origin) {
      throw new Error(`Open Admin at ${redirect.origin} to connect Google Drive.`);
    }
    const authUrl = new URL(data.authUrl);
    if (authUrl.origin !== "https://accounts.google.com") {
      throw new Error("The server returned an invalid Google sign-in URL.");
    }
    popup.location.replace(authUrl.toString());
  } catch (err) {
    popup.close();
    throw err;
  }
}
