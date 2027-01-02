import { render } from "@testing-library/react";
import { expect, test } from "vitest";
import { MemberFaces } from "@/components/MemberFaces";
import type { Community } from "@/lib/community";

const community = (count: number, faces: Community["faces"]) => ({ member_count: count, faces }) as Community;

test("menampilkan foto profil, inisial kalau belum ada foto, dan sisa anggota", () => {
  const { container } = render(<MemberFaces community={community(7, [{ initials: "A W", avatar_url: "http://api.test/a.jpg" }, { initials: "S M", avatar_url: null }])} />);
  expect(container.querySelector("img")).toHaveAttribute("src", "http://api.test/a.jpg");
  expect(container).toHaveTextContent("SM");
  expect(container).toHaveTextContent("+5");
});

test("tidak menampilkan apa pun tanpa data foto", () => {
  expect(render(<MemberFaces community={community(0, [])} />).container).toBeEmptyDOMElement();
});
