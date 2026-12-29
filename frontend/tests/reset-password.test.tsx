import { fireEvent, screen } from "@testing-library/react";
import { expect, test } from "vitest";
import { AdminLoginForm } from "@/app/(site)/admin/login/AdminLoginForm";
import { AuthForm } from "@/app/(site)/auth/AuthForm";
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
  [false, "/auth"],
  [true, "/admin/login"],
])("password diganti dengan kode, admin=%s", async (admin, back) => {
  const api = stubApi({ "POST /auth/code/request": { challenge_id: "c1", expires_in: 300 }, "POST /auth/code/reset": { is_admin: admin } });
  render(<ForgotPasswordForm admin={admin} />);
  fireEvent.change(screen.getByLabelText("Username atau email"), { target: { value: "ada@test.local" } });
  fireEvent.click(screen.getByRole("button", { name: "Kirim kode" }));
  fireEvent.change(await screen.findByLabelText(/Kode 6 digit/), { target: { value: "123456" } });
  fireEvent.change(screen.getByLabelText(/Password/), { target: { value: "password-baru-1" } });
  fireEvent.click(screen.getByRole("button", { name: "Simpan password" }));
  expect(await screen.findByRole("status")).toHaveTextContent("Semua perangkat sudah dikeluarkan");
  expect(screen.getByRole("link")).toHaveAttribute("href", back);
  expect(api).toHaveBeenCalledTimes(2);
});

test("login dari browser baru meminta kode", async () => {
  setSession(null);
  stubApi({ "POST /auth/login": { otp_required: true, challenge_id: "c1", expires_in: 300 } });
  render(<AuthForm initialMode="login" initialRole="RENTER" />);
  fireEvent.change(screen.getByLabelText("Username atau email"), { target: { value: "ada" } });
  fireEvent.change(screen.getByLabelText("Password"), { target: { value: "password-lama" } });
  fireEvent.click(screen.getByRole("button", { name: "Masuk" }));
  expect(await screen.findByLabelText(/Kode 6 digit/)).toBeInTheDocument();
});
