import { fireEvent, screen } from "@testing-library/react";
import { expect, test, vi } from "vitest";
import { AdminLoginForm } from "@/app/(site)/admin/login/AdminLoginForm";
import { AuthForm } from "@/app/(site)/auth/AuthForm";
import { ResetPasswordForm } from "@/app/(site)/reset-password/ResetPasswordForm";
import { ForgotPasswordForm } from "@/components/ForgotPasswordForm";
import { setSession } from "@/lib/api";
import { render, stubApi } from "./helpers";

test("tautan lupa password ada di kedua halaman login, tidak di pendaftaran", () => {
  setSession(null);
  const { unmount } = render(<AuthForm initialMode="login" initialRole="RENTER" />);
  expect(screen.getByRole("link", { name: "Lupa password?" })).toHaveAttribute("href", "/forgot-password");
  unmount();
  const register = render(<AuthForm initialMode="register" initialRole="RENTER" />);
  expect(screen.queryByRole("link", { name: "Lupa password?" })).not.toBeInTheDocument();
  register.unmount();
  render(<AdminLoginForm />);
  expect(screen.getByRole("link", { name: "Lupa password?" })).toHaveAttribute("href", "/admin/forgot-password");
});

test.each([
  [false, "/auth/password/forgot", "/auth"],
  [true, "/auth/admin/password/forgot", "/admin/login"],
])("minta link, admin=%s", async (admin, path, back) => {
  const api = stubApi({ [`POST ${path}`]: null });
  render(<ForgotPasswordForm admin={admin} />);
  fireEvent.change(screen.getByLabelText("Email"), { target: { value: "ada@test.local" } });
  fireEvent.click(screen.getByRole("button", { name: "Kirim link" }));
  expect(await screen.findByRole("status")).toHaveTextContent("Kalau ada@test.local punya akun");
  expect(screen.getByRole("link")).toHaveAttribute("href", back);
  expect(api).toHaveBeenCalledOnce();
});

test.each([[false, "/auth"], [true, "/admin/login"]])("password baru memakai token dari link, admin=%s", async (is_admin, login) => {
  window.history.replaceState(null, "", "/reset-password#TOKEN123");
  const api = stubApi({ "POST /auth/password/reset": { is_admin } });
  render(<ResetPasswordForm />);
  fireEvent.change(screen.getByLabelText(/Password/), { target: { value: "password-baru-1" } });
  fireEvent.click(screen.getByRole("button", { name: "Simpan password" }));
  expect(await screen.findByRole("link", { name: "Masuk" })).toHaveAttribute("href", login);
  expect(api).toHaveBeenCalledWith(expect.any(String), expect.objectContaining({ body: '{"password":"password-baru-1","token":"TOKEN123"}' }));
  expect(window.location.hash).toBe("");
});

test("link kedaluwarsa menawarkan link baru", async () => {
  vi.stubGlobal("fetch", vi.fn(async () => Response.json({ success: false, message: "x", data: null, error: { code: "RESET_EXPIRED" } }, { status: 410 })));
  render(<ResetPasswordForm />);
  fireEvent.change(screen.getByLabelText(/Password/), { target: { value: "password-baru-1" } });
  fireEvent.click(screen.getByRole("button", { name: "Simpan password" }));
  expect(await screen.findByRole("alert")).toHaveTextContent("sudah dipakai atau kedaluwarsa");
  expect(screen.getByRole("link", { name: "Minta link baru" })).toHaveAttribute("href", "/forgot-password");
});
