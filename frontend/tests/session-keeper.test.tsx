import { act } from "@testing-library/react";
import { afterEach, beforeEach, expect, test, vi } from "vitest";
import { SessionKeeper } from "@/components/SessionKeeper";
import { getSession, setSession } from "@/lib/api";
import type { Role } from "@/lib/types";
import { customer, render, stubApi } from "./helpers";

const as = (role: Role) => ({ ...customer, user: { ...customer.user, role } });

beforeEach(() => void vi.useFakeTimers());
afterEach(() => void vi.useRealTimers());

test("sesi superadmin diperpanjang mulai separuh masa berlakunya, dan seterusnya", async () => {
  setSession(as("superadmin")); // 1 jam
  const api = stubApi({ "POST /auth/session/renew": as("superadmin") });
  render(<SessionKeeper />);
  await act(() => vi.advanceTimersByTimeAsync(29 * 60_000));
  expect(api).not.toHaveBeenCalled();
  await act(() => vi.advanceTimersByTimeAsync(2 * 60_000));
  expect(api).toHaveBeenCalledOnce();
  await act(() => vi.advanceTimersByTimeAsync(3 * 3600_000));
  expect(getSession()?.user.role).toBe("superadmin");
});

test("role lain tidak diperpanjang", async () => {
  setSession(as("co_admin"));
  const api = stubApi({});
  render(<SessionKeeper />);
  await act(() => vi.advanceTimersByTimeAsync(61 * 60_000));
  expect(api).not.toHaveBeenCalled();
  expect(getSession()).toBeNull();
});
