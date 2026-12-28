// PandaLive issues sessKey to guests too. Only its own login_info endpoint can
// distinguish a guest jar from a signed-in one. No credentials go to VodLabs.
import { proxiedFetch } from "./proxy-gate";

type LoginCookie = { name: string; value: string; domain?: string };
type LoginFetch = (url: string, init: RequestInit) => Promise<Response>;

// null means the check failed, not that the account signed out.
export async function checkPandaLiveLogin(
  cookies: LoginCookie[],
  send: LoginFetch = proxiedFetch,
): Promise<boolean | null> {
  const own = cookies.filter((cookie) => {
    const host = cookie.domain?.replace(/^\./, "").toLowerCase();
    return host === "pandalive.co.kr" || host?.endsWith(".pandalive.co.kr");
  });
  if (!own.some((c) => c.name === "sessKey" && c.value)) return false;
  if (own.some((c) => /[\r\n;=\s]/.test(c.name) || /[\r\n;]/.test(c.value))) return null;
  try {
    const response = await send("https://api.pandalive.co.kr/v1/member/login_info", {
      method: "POST",
      redirect: "error",
      signal: AbortSignal.timeout(5000),
      headers: {
        Cookie: own.map((c) => `${c.name}=${c.value}`).join("; "),
        Origin: "https://www.pandalive.co.kr",
        Referer: "https://www.pandalive.co.kr/",
        "Content-Type": "application/x-www-form-urlencoded",
      },
      body: "",
    });
    if (!response.ok) return null;
    const data = await response.json();
    if (data?.result !== true) return null;
    const signedIn = data?.loginInfo?.userInfo?.isLogin;
    return typeof signedIn === "boolean" ? signedIn : null;
  } catch {
    // Never log a request or exception containing the Cookie header.
    return null;
  }
}
