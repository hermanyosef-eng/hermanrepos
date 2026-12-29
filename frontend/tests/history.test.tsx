import { screen } from "@testing-library/react";
import { expect, test } from "vitest";
import { HistoryView } from "@/components/HistoryView";
import { setSession } from "@/lib/api";
import { render, stubApi } from "./helpers";

test("riwayat tampil sebagai tabel: siapa, apa, sebelum dan sesudah; rahasia tidak ditampilkan", async () => {
  setSession(null);
  stubApi({
    "GET /history/account": [
      { id: 2, entity: "users", action: "update", actor_id: "", actor_role: "", changes: { full_name: ["Ada", "Ada Baru"], password_hash: null }, created_at: "2026-12-30T01:00:00Z" },
    ],
  });
  render(<HistoryView />);
  const table = await screen.findByRole("table");
  expect(table).toHaveTextContent("Sistem");
  expect(table).toHaveTextContent("Akun · Diubah");
  expect(table).toHaveTextContent("Nama: Ada → Ada Baru");
  expect(table).toHaveTextContent("Password: diganti");
  expect(screen.queryByRole("navigation", { name: "Halaman" })).not.toBeInTheDocument();
});
