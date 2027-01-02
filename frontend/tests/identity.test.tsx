import { act, fireEvent, screen, waitFor, within } from "@testing-library/react";
import { afterEach, beforeEach, describe, expect, test, vi } from "vitest";
import { AuthForm } from "@/app/(site)/auth/AuthForm";
import AuthPage from "@/app/(site)/auth/page";
import { OAuthCallback } from "@/app/(site)/auth/callback/OAuthCallback";
import { CompleteProfileForm } from "@/app/(site)/complete-profile/CompleteProfileForm";
import { Onboarding } from "@/app/(site)/owner/onboarding/Onboarding";
import { ForcePasswordChange } from "@/app/(site)/admin/force-password-change/ForcePasswordChange";
import { VerifyIdentity } from "@/app/(site)/admin/verify-identity/VerifyIdentity";
import { AdminShell } from "@/app/admin/AdminShell";
import { KycReviews } from "@/app/admin/kyc/KycReviews";
import { OwnerFinance } from "@/app/owner/finance/OwnerFinance";
import { ProfileGate } from "@/components/ProfileGate";
import { Providers } from "@/components/Providers";
import { api, getSession, setSession } from "@/lib/api";
import type { BankAccount, Finance, Kyc, KycReview, Profile, Session } from "@/lib/types";
import { customer, render, router, stubApi, stubXHR } from "./helpers";

vi.mock("@/lib/guard", () => ({ getViewer: async () => null })); // tamu

const profile: Profile = {
  id: "u1", name: "Raka", username: "raka", email: "raka@test.local", location: "Bandung", phone: "0812000111", role: "customer",
  is_active: true, is_verified: true, created_at: "2026-01-01T00:00:00Z", is_spaceowner: false, display_name: null, owner_display_name: null, owner_contact_phone: null, owner_contact_email: null, avatar_url: null,
  phone_verified: true, profile_completed: true, has_password: true, kyc_status: null, password_expires_at: null, registered_country: "ID",
};
const kyc: Kyc = {
  id: "k1", country: "ID", document_type: "KTP", id_number: "••••••••••••0001", id_document_url: "/kyc/files/ktp.jpg", selfie_with_id_url: "/kyc/files/selfie.jpg",
  photo_360_url: ["/kyc/files/d.jpg", "/kyc/files/l.jpg", "/kyc/files/r.jpg"], full_name: "", address: "", details: {}, status: "PENDING", rejection_reason: null, submitted_at: "2026-01-02T00:00:00Z",
};
const account: BankAccount = { id: "b1", bank_name: "Bank Central Asia (BCA)", account_number: "••••••7890", account_holder_name: "RAKA", is_verified: true, is_primary: true };
const incomplete: Session = { ...customer, user: { ...customer.user, profile_completed: false } };
const coAdmin: Session = { ...customer, user: { ...customer.user, role: "co_admin" } };
const goTo = (path: string) => window.history.replaceState(null, "", path);
const bodyOf = (mock: ReturnType<typeof stubApi>, path: string) => JSON.parse(String(mock.mock.calls.find(([url]) => url.endsWith(path))?.[1]?.body));
const type = (name: string | RegExp, value: string) => fireEvent.change(screen.getByRole("textbox", { name }), { target: { value } });

beforeEach(() => {
  vi.stubGlobal("matchMedia", () => ({ matches: false, addListener() {}, removeListener() {}, addEventListener() {}, removeEventListener() {} }));
  URL.createObjectURL = vi.fn(() => "blob:foto");
  URL.revokeObjectURL = vi.fn();
  sessionStorage.clear();
});
afterEach(() => vi.useRealTimers());

describe("login Google dan Apple", () => {
  test("tombolnya mengirim hash dari rahasia yang tetap di browser", async () => {
    const assign = vi.fn();
    vi.stubGlobal("location", { ...window.location, protocol: "http:", assign });
    render(<AuthForm initialMode="login" initialRole="RENTER" next="/messages" />);
    expect(screen.getByRole("button", { name: "Lanjutkan dengan Google" })).toBeInTheDocument();
    fireEvent.click(screen.getByRole("button", { name: "Lanjutkan dengan Apple" }));
    await waitFor(() => expect(assign).toHaveBeenCalledOnce());
    const url = new URL(assign.mock.calls[0][0]);
    expect(url.pathname).toBe("/api/v1/auth/oauth/apple");
    const pending = JSON.parse(sessionStorage.getItem("lockinspace.oauth")!);
    expect(pending.next).toBe("/messages");
    const digest = new Uint8Array(await crypto.subtle.digest("SHA-256", new TextEncoder().encode(pending.verifier)));
    expect(url.searchParams.get("challenge")).toBe([...digest].map((b) => b.toString(16).padStart(2, "0")).join(""));
    expect(assign.mock.calls[0][0]).not.toContain(pending.verifier);
  });

  test("kegagalan dari auth-service dijelaskan, nilai asing diabaikan", async () => {
    const { unmount } = render(await AuthPage({ searchParams: Promise.resolve({ oauth: "taken" }) }));
    expect(screen.getByRole("alert")).toHaveTextContent("Email ini sudah punya akun di sini");
    unmount();
    render(await AuthPage({ searchParams: Promise.resolve({ oauth: "<b>x</b>" }) }));
    expect(screen.queryByRole("alert")).not.toBeInTheDocument();
  });

  test.each([
    ["akun lama", customer, "/messages"],
    ["akun baru", incomplete, "/complete-profile?next=%2Fmessages"],
  ])("callback menukar kode sekali lalu membuka halaman (%s)", async (_name, session, to) => {
    sessionStorage.setItem("lockinspace.oauth", JSON.stringify({ verifier: "v1", next: "/messages" }));
    goTo("/auth/callback#code=abc");
    const mock = stubApi({ "POST /auth/oauth/exchange": session });
    render(<OAuthCallback />);
    await waitFor(() => expect(router.replace).toHaveBeenCalledWith(to));
    expect(bodyOf(mock, "/exchange")).toEqual({ code: "abc", verifier: "v1" });
    expect(getSession()?.user.id).toBe("u1");
    expect(window.location.hash).toBe("");
    expect(sessionStorage.getItem("lockinspace.oauth")).toBeNull();
  });

  test("callback tanpa login yang dimulai di tab ini ditolak", async () => {
    goTo("/auth/callback#code=milik-orang-lain");
    const mock = stubApi({});
    render(<OAuthCallback />);
    expect(await screen.findByRole("alert")).toHaveTextContent("Login tidak bisa diselesaikan");
    expect(screen.getByRole("link", { name: "Kembali ke halaman masuk" })).toHaveAttribute("href", "/auth");
    expect(mock).not.toHaveBeenCalled();
  });
});

describe("melengkapi profil", () => {
  test("akun baru dialihkan dari halaman mana pun, akun lama tidak", async () => {
    goTo("/explore");
    setSession(customer);
    const { unmount } = render(<ProfileGate />);
    await act(async () => {});
    expect(router.replace).not.toHaveBeenCalled();
    unmount();
    setSession(incomplete);
    const gate = render(<ProfileGate />);
    await waitFor(() => expect(router.replace).toHaveBeenCalledWith("/complete-profile?next=%2Fexplore"));
    gate.unmount();
    router.replace.mockClear();
    goTo("/complete-profile");
    render(<ProfileGate />);
    await act(async () => {});
    expect(router.replace).not.toHaveBeenCalled();
  });

  test("username, WhatsApp, dan lokasi disimpan lalu kembali ke tujuan", async () => {
    setSession(incomplete);
    const mock = stubApi({ "POST /users/me/complete-profile": { ...customer, user: { ...customer.user, profile_completed: true } } });
    render(<CompleteProfileForm next="/messages" />);
    type(/^Username/, "raka.p");
    type("Nomor WhatsApp", "081234567890");
    type("Lokasi", "Bandung");
    fireEvent.click(screen.getByRole("button", { name: "Simpan dan lanjutkan" }));
    await waitFor(() => expect(router.replace).toHaveBeenCalledWith("/messages"));
    expect(bodyOf(mock, "/complete-profile")).toEqual({ username: "raka.p", phone: "081234567890", location: "Bandung" });
  });
});

describe("wizard space owner", () => {
  const start = (data: { profile?: Partial<Profile>; kyc?: Kyc | null; accounts?: BankAccount[]; more?: Record<string, unknown> }) => {
    setSession(customer);
    const mock = stubApi({ "GET /users/me": { ...profile, ...data.profile }, "GET /kyc/me": data.kyc ?? null, "GET /bank-accounts/me": data.accounts ?? [], "GET /banks": [{ code: "BCA", name: "Bank Central Asia (BCA)" }], ...data.more });
    render(<Onboarding next="/owner/dashboard" />);
    return mock;
  };
  const step = () => screen.getAllByRole("listitem").find((li) => li.getAttribute("aria-current") === "step")!;

  test("langkah 1: OTP dikirim, kirim ulang dihitung mundur, lalu diverifikasi", async () => {
    const mock = start({ profile: { is_verified: false, phone_verified: false }, more: { "POST /auth/otp/send": { channel: "email", expires_in: 300, resend_in: 60 }, "POST /auth/otp/verify": { ...profile, phone_verified: false } } });
    await screen.findByRole("heading", { name: "Verifikasi email & nomor telepon" });
    expect(screen.queryByRole("textbox", { name: /^NIK/ })).not.toBeInTheDocument();
    vi.useFakeTimers();
    fireEvent.click(screen.getAllByRole("button", { name: "Kirim kode" })[0]);
    await act(async () => vi.advanceTimersByTime(0));
    await act(async () => {});
    expect(screen.getByText(/Kode dikirim ke/)).toHaveTextContent("raka@test.local");
    expect(screen.getByRole("button", { name: "Kirim ulang dalam 60 dtk" })).toBeDisabled();
    act(() => void vi.advanceTimersByTime(20_000));
    expect(screen.getByRole("button", { name: "Kirim ulang dalam 40 dtk" })).toBeDisabled();
    act(() => void vi.advanceTimersByTime(41_000));
    expect(screen.getByRole("button", { name: "Kirim ulang" })).toBeEnabled();
    vi.useRealTimers();
    const code = screen.getByRole("textbox", { name: "Kode 6 digit" });
    expect(code).toHaveAttribute("autocomplete", "one-time-code");
    fireEvent.change(code, { target: { value: "123456" } });
    fireEvent.click(screen.getByRole("button", { name: "Verifikasi" }));
    expect(await screen.findByText("Terverifikasi")).toBeInTheDocument();
    expect(bodyOf(mock, "/otp/verify")).toEqual({ channel: "email", code: "123456" });
    expect(getSession()?.user.is_verified).toBe(true);
    // WhatsApp belum, jadi langkahnya belum pindah.
    expect(within(step()).getByRole("heading")).toHaveTextContent("Verifikasi email & nomor telepon");
  });

  test("langkah 1: nomor yang kosong diisi dulu", async () => {
    const mock = start({ profile: { phone: null, phone_verified: false }, more: { "PATCH /users/me": { ...profile, phone: "+62812000111", phone_verified: false } } });
    expect(await screen.findByRole("combobox", { name: "Negara akun" })).toHaveValue("ID");
    // Awalan nomor diperiksa saat diketik.
    fireEvent.change(screen.getByRole("textbox", { name: "Nomor WhatsApp" }), { target: { value: "+81 90 1234 5678" } });
    expect(screen.getByRole("alert")).toHaveTextContent("Nomor telepon harus diawali +62 sesuai negara akun");
    expect(screen.getByRole<HTMLInputElement>("textbox", { name: /^Nomor WhatsApp/ }).checkValidity()).toBe(false);
    fireEvent.change(await screen.findByRole("textbox", { name: "Nomor WhatsApp" }), { target: { value: "0812000111" } });
    fireEvent.click(screen.getByRole("button", { name: "Simpan nomor" }));
    expect(await screen.findByRole("button", { name: "Kirim kode" })).toBeInTheDocument();
    expect(mock.mock.calls.some(([, init]) => init?.method === "PATCH" && init.body === JSON.stringify({ phone: "0812000111", registered_country: "ID" }))).toBe(true);
  });

  test("langkah 2: kelima foto wajib selesai diupload sebelum bisa dikirim", async () => {
    const sent = stubXHR();
    const mock = start({ more: { "POST /kyc/submit": kyc } });
    fireEvent.change(await screen.findByRole("textbox", { name: /^NIK/ }), { target: { value: "3273010101010001" } });
    const submit = screen.getByRole("button", { name: "Kirim untuk diperiksa" });
    const inputs = [...step().querySelectorAll<HTMLInputElement>('input[type="file"]')];
    expect(inputs).toHaveLength(5);
    fireEvent.change(inputs[0], { target: { files: [new File(["x"], "ktp.pdf", { type: "application/pdf" })] } });
    expect(await screen.findByText(/Foto harus JPG, PNG, atau WebP/)).toBeInTheDocument();
    for (const [i, input] of inputs.entries()) {
      expect(submit).toBeDisabled();
      fireEvent.change(input, { target: { files: [new File(["x"], `f${i}.jpg`, { type: "image/jpeg" })] } });
      await waitFor(() => expect(sent).toHaveLength(i + 1));
      expect(sent[i].url).toContain("/kyc/files");
      act(() => sent[i].progress(1, 2));
      expect(screen.getByRole("progressbar", { name: `f${i}.jpg` })).toBeInTheDocument();
      await act(async () => sent[i].reply(201, { name: `u1_${i}.jpg` }));
    }
    await waitFor(() => expect(submit).toBeEnabled());
    fireEvent.click(submit);
    expect(await screen.findByText("Sedang diperiksa")).toBeInTheDocument();
    expect(bodyOf(mock, "/kyc/submit")).toEqual({ country: "ID", document_type: "KTP", id_number: "3273010101010001", full_name: "Raka", id_document: "u1_0.jpg", selfie_with_id: "u1_1.jpg", photo_360: ["u1_2.jpg", "u1_3.jpg", "u1_4.jpg"] });
    expect(within(step()).getByRole("heading")).toHaveTextContent("Hubungkan rekening bank");
  });

  test("langkah 2: negara menentukan jenis dokumen, nomor, dan label foto", async () => {
    const sent = stubXHR();
    start({ profile: { phone: null, registered_country: null, phone_verified: true, is_verified: true } });
    const country = await screen.findByRole("combobox", { name: "Negara penerbit dokumen" });
    const doc = screen.getByRole("combobox", { name: "Jenis dokumen" });
    const options = () => within(doc).getAllByRole("option").map((o) => o.textContent);
    const number = () => step().querySelector<HTMLInputElement>('input[name="id_number"]')!;
    const files = () => [...step().querySelectorAll<HTMLInputElement>('input[type="file"]')];
    expect(within(country).getAllByRole("option").map((o) => o.getAttribute("value"))).toEqual(["ID", "AU", "JP", "MY", "SG"]);
    expect(options()).toEqual(["KTP (NIK 16 digit)", "Paspor"]);
    expect(screen.getByLabelText(/^Foto KTP/)).toBeInTheDocument();
    expect(number().pattern).toBe("[0-9]{16}");

    // Nomor dan foto KTP tidak boleh terbawa menjadi milik dokumen lain; foto 360° tetap.
    fireEvent.change(number(), { target: { value: "3273010101010001" } });
    for (const i of [0, 2]) {
      fireEvent.change(files()[i], { target: { files: [new File(["x"], `f${i}.jpg`, { type: "image/jpeg" })] } });
      await waitFor(() => expect(sent.length).toBeGreaterThan(i / 2));
      await act(async () => sent[i / 2].reply(201, { name: `u1_${i}.jpg` }));
    }
    fireEvent.change(country, { target: { value: "JP" } });
    expect(options()).toEqual(["My Number Card (マイナンバーカード)", "SIM Jepang (運転免許証)", "Kartu Residen / Zairyu Card (在留カード)", "Paspor"]);
    expect(doc).toHaveValue("MY_NUMBER");
    expect(screen.getByLabelText(/^Foto My Number Card/)).toBeInTheDocument();
    expect(screen.getByLabelText(/^Selfie bersama My Number Card/)).toBeInTheDocument();
    expect(screen.queryByLabelText(/^Foto KTP/)).not.toBeInTheDocument();
    expect(number()).toHaveValue("");
    expect(number()).toHaveAttribute("placeholder", "123456789012");
    expect(number().pattern).toBe("[0-9]{12}");
    expect(screen.queryByText("f0.jpg")).not.toBeInTheDocument();
    expect(screen.getByText("f2.jpg")).toBeInTheDocument();

    fireEvent.change(doc, { target: { value: "PASSPORT" } });
    expect(screen.getByRole("textbox", { name: /^Nomor Paspor/ })).toBe(number());
    expect(number().pattern).toBe("[A-Za-z0-9]{6,9}");
    expect(screen.getByLabelText(/^Selfie bersama Paspor/)).toBeInTheDocument();
    fireEvent.change(country, { target: { value: "AU" } });
    expect(options()).toEqual(["SIM Australia", "Paspor", "Kartu Photo ID"]);
    expect(doc).toHaveValue("DRIVER_LICENSE");
    expect(number().pattern).toBe("[A-Za-z0-9]{6,12}");
  });

  test("langkah 2: penolakan menampilkan alasannya dan formulir baru", async () => {
    start({ kyc: { ...kyc, status: "REJECTED", rejection_reason: "Foto KTP buram" } });
    expect(await screen.findByText(/Foto KTP buram/)).toBeInTheDocument();
    expect(screen.getByRole("textbox", { name: /^NIK/ })).toBeInTheDocument();
  });

  test("langkah 3 dan 4: rekening dihubungkan, lalu mode owner aktif", async () => {
    const accounts: BankAccount[] = [];
    const mock = start({ kyc, accounts, more: { "POST /bank-accounts/link": account, "POST /users/me/partner-capabilities": { ...customer, user: { ...customer.user, is_spaceowner: true } } } });
    await screen.findByRole("option", { name: "Bank Central Asia (BCA)" });
    fireEvent.change(screen.getByRole("combobox", { name: "Bank" }), { target: { value: "BCA" } });
    type("Nomor rekening", "1234567890");
    accounts.push(account);
    fireEvent.click(screen.getByRole("button", { name: "Verifikasi & Hubungkan Rekening" }));
    expect(await screen.findByText("••••••7890")).toBeInTheDocument();
    expect(bodyOf(mock, "/link")).toEqual({ bank_code: "BCA", account_number: "1234567890" });

    type(/^Nama Toko/, "Studio Raka");
    fireEvent.click(screen.getByRole("button", { name: "Aktifkan fitur hosting" }));
    await waitFor(() => expect(router.push).toHaveBeenCalledWith("/owner/dashboard"));
    expect(bodyOf(mock, "/partner-capabilities")).toEqual({ owner_display_name: "Studio Raka", location: "Bandung", capabilities: ["spaces"] });
    expect(getSession()?.user.is_spaceowner).toBe(true);
  });

  test("keuangan: payout yang ditahan mengarah ke wizard", async () => {
    setSession(customer);
    const finance: Finance = { totals: [], kyc_verified: false, transactions: [] };
    const now = new Date();
    stubApi({ "GET /owner/payouts": { balances: [{ currency: "IDR", available: 0 }], kyc_verified: false, bank_account: null, payouts: [] }, "GET /owner/finance": finance, "GET /owner/reports/finance": { year: now.getFullYear(), month: now.getMonth() + 1, totals: [], transactions: [], tiers: [] } });
    render(<OwnerFinance />);
    expect(await screen.findByRole("link", { name: "Lihat verifikasi" })).toHaveAttribute("href", "/owner/onboarding");
  });
});

describe("admin", () => {
  const review: KycReview = { ...kyc, id_number: "3273010101010001", user_name: "Dewi", user_email: "dewi@test.local", user_role: "customer" };
  function stubReviews(rows: KycReview[]) {
    const mock = vi.fn(async (input: string, init?: RequestInit) => {
      if (input.includes("/ktp-file")) return new Response(new Blob(["x"]));
      if (init?.method === "POST") rows[0] = { ...rows[0], status: input.endsWith("/approve") ? "VERIFIED" : "REJECTED" };
      return Response.json({ success: true, message: "OK", data: [...rows], error: null });
    });
    vi.stubGlobal("fetch", mock);
    return mock;
  }

  beforeEach(() => {
    // jsdom belum punya showModal/close untuk <dialog>.
    HTMLDialogElement.prototype.showModal = function () {
      this.setAttribute("open", "");
    };
    HTMLDialogElement.prototype.close = function () {
      this.removeAttribute("open");
    };
  });

  test("KYC: foto diambil dengan cookie login, lalu disetujui", async () => {
    setSession(coAdmin);
    goTo("/admin/verifications?k=k1");
    const mock = stubReviews([{ ...review }]);
    const { unmount } = render(<KycReviews />);
    expect(await screen.findByText("3273010101010001")).toBeInTheDocument();
    const fetched = () => mock.mock.calls.filter(([url]) => url.includes("/ktp-file"));
    expect(fetched()).toHaveLength(0); // tidak ada akses tercatat sebelum admin membukanya
    fireEvent.click(screen.getByRole("button", { name: "Lihat dokumen" }));
    for (const name of ["Foto KTP", "Selfie bersama KTP", "Menghadap depan", "Sisi kiri", "Sisi kanan"]) {
      expect(await screen.findByRole("img", { name })).toHaveAttribute("src", "blob:foto");
    }
    expect(screen.queryByRole("link", { name: /ukuran penuh/ })).not.toBeInTheDocument();
    expect(screen.getAllByText(new RegExp(`FOR LOCKINSPACE VERIFICATION ONLY • ${coAdmin.user.email}`)).length).toBeGreaterThan(0);
    expect(fetched()).toHaveLength(5);
    expect(fetched().every(([, init]) => init?.credentials === "include" && init.cache === "no-store")).toBe(true);
    fireEvent.click(screen.getByRole("button", { name: "Tutup" }));
    expect(URL.revokeObjectURL).toHaveBeenCalledWith("blob:foto");
    fireEvent.click(screen.getByRole("button", { name: "Setujui" }));
    await waitFor(() => expect(screen.queryByRole("button", { name: "Setujui" })).not.toBeInTheDocument());
    const post = mock.mock.calls.find(([, init]) => init?.method === "POST")!;
    expect(post[0]).toContain("/admin/verifications/k1/approve");
    unmount();
  });

  test("KYC: negara dan jenis dokumen tampil di antrean dan di rinciannya", async () => {
    setSession(coAdmin);
    goTo("/admin/verifications?k=k1");
    stubReviews([{ ...review, country: "JP", document_type: "RESIDENCE_CARD", id_number: "AB12345678CD" }, { ...review, id: "k2", country: "AU", document_type: "PASSPORT" }]);
    render(<KycReviews />);
    const [first, second] = within(await screen.findByRole("list", { name: "Daftar verifikasi identitas" })).getAllByRole("listitem");
    expect(within(first).getByText("JP")).toHaveClass("badge-info");
    expect(first).toHaveTextContent("Kartu Residen");
    expect(within(second).getByText("AU")).toHaveAttribute("title", "Australia");
    expect(second).toHaveTextContent("Paspor");
    expect(screen.getByText("Nomor Kartu Residen")).toBeInTheDocument();
    expect(screen.getByText("AB12345678CD")).toBeInTheDocument();
    expect(screen.getByRole("button", { name: "Lihat dokumen" })).toBeInTheDocument();
  });

  test("KYC: penolakan wajib memakai alasan", async () => {
    setSession(coAdmin);
    goTo("/admin/verifications?k=k1");
    const mock = stubReviews([{ ...review }]);
    render(<KycReviews />);
    fireEvent.click(await screen.findByRole("button", { name: "Tolak" }));
    const reason = screen.getByRole("textbox", { name: /^Alasan/ });
    expect(reason).toBeRequired();
    fireEvent.change(reason, { target: { value: "Foto KTP buram" } });
    fireEvent.click(screen.getByRole("button", { name: "Tolak" }));
    await waitFor(() => expect(mock.mock.calls.some(([, init]) => init?.method === "POST" && init.body === JSON.stringify({ reason: "Foto KTP buram" }))).toBe(true));
  });

  test("wajib ganti password: sesi baru dipakai lalu area admin terbuka", async () => {
    setSession(coAdmin);
    stubApi({ "PATCH /users/me/password": { ...coAdmin, user: { ...coAdmin.user, full_name: "Sesi Baru" } } });
    render(<ForcePasswordChange />);
    expect(await screen.findByRole("heading", { name: "Ganti password" })).toBeInTheDocument();
    for (const [label, value] of [["Password saat ini", "lama12345"], ["Password baru (minimal 8 karakter)", "baru12345"], ["Konfirmasi password baru", "baru12345"]]) fireEvent.change(screen.getByLabelText(label), { target: { value } });
    fireEvent.click(screen.getByRole("button", { name: "Ganti password" }));
    await waitFor(() => expect(router.replace).toHaveBeenCalledWith("/admin"));
    expect(getSession()?.user.full_name).toBe("Sesi Baru");
  });

  test("verifikasi identitas co_admin membuka portal setelah terkirim", async () => {
    setSession(coAdmin);
    stubApi({ "GET /kyc/me": kyc, "GET /users/me": profile });
    render(<VerifyIdentity />);
    expect(await screen.findByRole("link", { name: "Buka portal admin" })).toHaveAttribute("href", "/admin");
  });

  test("password yang habis saat halaman terbuka mengalihkan admin", async () => {
    setSession(coAdmin);
    goTo("/admin/users");
    stubApi({ "GET /conversations": [], "GET /notifications": { unread_count: 0, notifications: [] }, "GET /admin/notifications": { count: 0, cancellations: [] } });
    render(<Providers><AdminShell>isi</AdminShell></Providers>);
    await screen.findByText("isi");
    vi.stubGlobal("fetch", async () => Response.json({ success: false, message: "x", data: null, error: { code: "PASSWORD_CHANGE_REQUIRED" } }, { status: 403 }));
    await act(async () => void (await api("/admin/users").catch(() => undefined)));
    expect(router.replace).toHaveBeenCalledWith("/admin/force-password-change");
  });
});
