import { fireEvent, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { expect, test, vi } from "vitest";
import { FloatingSpaceSearch } from "@/components/FloatingSpaceSearch";
import { render } from "./helpers";

const categories = [
  { id: "1", name: "Studio Musik", slug: "music-studio", icon: "music" },
  { id: "2", name: "Podcast", slug: "podcast", icon: "mic" },
];

test("mengirim kategori, lokasi, tanggal, durasi, dan kapasitas yang dipilih", async () => {
  const onSearch = vi.fn();
  render(<FloatingSpaceSearch categories={categories} onSearch={onSearch} />);
  await userEvent.click(screen.getByRole("button", { name: "Podcast" }));
  await userEvent.type(screen.getByLabelText("Lokasi / Space"), "Kemang");
  fireEvent.change(screen.getByLabelText("Tanggal"), { target: { value: "2030-01-07" } });
  await userEvent.selectOptions(screen.getByLabelText("Durasi"), "4 jam");
  await userEvent.selectOptions(screen.getByLabelText("Kapasitas"), "6–10 orang");
  expect(onSearch).not.toHaveBeenCalled();
  await userEvent.click(screen.getByRole("button", { name: "Cari" }));
  expect(onSearch).toHaveBeenCalledExactlyOnceWith({ category: "podcast", query: "Kemang", date: "2030-01-07", duration: 4, capacity: 10 });
});

test("nilai awal: semua kategori, 2 jam, 5 orang", async () => {
  const onSearch = vi.fn();
  render(<FloatingSpaceSearch categories={categories} onSearch={onSearch} />);
  await userEvent.click(screen.getByRole("button", { name: "Cari" }));
  expect(onSearch).toHaveBeenCalledWith({ category: "all", query: "", date: "", duration: 2, capacity: 5 });
});

test("hanya satu kategori yang aktif", async () => {
  render(<FloatingSpaceSearch categories={categories} onSearch={vi.fn()} />);
  await userEvent.click(screen.getByRole("button", { name: "Studio Musik" }));
  expect(screen.getByRole("button", { name: "Studio Musik", pressed: true })).toBeInTheDocument();
  expect(screen.getAllByRole("button", { pressed: true })).toHaveLength(1);
});
