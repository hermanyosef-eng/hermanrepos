import { afterEach, describe, expect, it, vi } from "vitest";
import { ApiError, REPLACED_KEY, unwrap } from "@/lib/api";

describe("session_replaced", () => {
  afterEach(() => {
    localStorage.clear();
    vi.unstubAllGlobals();
  });

  it("membuang sesi, menandai alasannya, dan membuka halaman login admin", () => {
    const assign = vi.fn();
    vi.stubGlobal("location", { pathname: "/admin/users", assign });
    localStorage.setItem("lockinspace.session", "{}");
    expect(() => unwrap(401, { success: false, message: "x", data: null, error: { code: "SESSION_REPLACED" } })).toThrow(ApiError);
    expect(localStorage.getItem("lockinspace.session")).toBeNull();
    expect(localStorage.getItem(REPLACED_KEY)).toBe("SESSION_REPLACED");
    expect(assign).toHaveBeenCalledWith("/admin/login");
  });

  it("401 biasa tidak dianggap digantikan", () => {
    expect(() => unwrap(401, { success: false, message: "x", data: null, error: { code: "INVALID_TOKEN" } })).toThrow(ApiError);
    expect(localStorage.getItem(REPLACED_KEY)).toBeNull();
  });
});
