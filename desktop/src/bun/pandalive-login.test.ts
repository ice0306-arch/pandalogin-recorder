import { expect, test } from "bun:test";
import { checkPandaLiveLogin } from "./pandalive-login";

const jar = [{ name: "sessKey", value: "test-session", domain: ".pandalive.co.kr" }];
const answer = (isLogin: boolean) => new Response(JSON.stringify({
  result: true, loginInfo: { userInfo: { isLogin } },
}));

test("a guest sessKey is not a signed-in account", async () => {
  expect(await checkPandaLiveLogin(jar, async () => answer(false))).toBe(false);
});

test("checks only PandaLive and strips unrelated cookies", async () => {
  let called = false;
  const result = await checkPandaLiveLogin([
    ...jar,
    { name: "other", value: "private", domain: "google.com" },
    { name: "fake", value: "private", domain: "pandalive.co.kr.evil.test" },
  ], async (url, init) => {
    called = true;
    expect(url).toBe("https://api.pandalive.co.kr/v1/member/login_info");
    expect(init.method).toBe("POST");
    expect(init.redirect).toBe("error");
    expect(new Headers(init.headers).get("Cookie")).toBe("sessKey=test-session");
    expect(init.signal).toBeInstanceOf(AbortSignal);
    return answer(true);
  });
  expect(called).toBe(true);
  expect(result).toBe(true);
});

test("missing session never makes a request", async () => {
  expect(await checkPandaLiveLogin([], async () => {
    throw new Error("must not be called");
  })).toBe(false);
});

test("network, HTTP and malformed responses leave health undecided", async () => {
  for (const request of [
    async () => { throw new Error("offline"); },
    async () => new Response("down", { status: 503 }),
    async () => new Response("not JSON"),
    async () => new Response(JSON.stringify({ result: false })),
    async () => new Response(JSON.stringify({ result: true, loginInfo: {} })),
    async () => new Response(JSON.stringify({ result: true, loginInfo: { userInfo: { isLogin: "true" } } })),
  ]) {
    expect(await checkPandaLiveLogin(jar, request)).toBeNull();
  }
});

test("rejects cookie header injection before making a request", async () => {
  let called = false;
  expect(await checkPandaLiveLogin([
    { ...jar[0]!, value: "secret\r\nInjected: header" },
  ], async () => { called = true; return answer(true); })).toBeNull();
  expect(called).toBe(false);
});
