import assert from "node:assert/strict";
import { test } from "node:test";
import { youtubeId } from "./collections/fields.ts";
import { localTime, schedule, slugify } from "./schedule.ts";

test("jam ditulis menurut zona acara", () => {
  assert.equal(localTime("2027-01-09T12:00:00.000Z", "Asia/Jakarta"), "2027-01-09T19:00");
  assert.equal(localTime("2027-01-09T12:00:00.000Z", "Asia/Jayapura"), "2027-01-09T21:00");
});

test("event hilang tengah malam sesudah hari terakhirnya", () => {
  // Selesai 10 Januari 00.30 WIB: masih dihitung hari ke-10, hilang 11 Januari 00.00 WIB.
  assert.deepEqual(schedule("2027-01-09T12:00:00.000Z", "2027-01-09T17:30:00.000Z", "Asia/Jakarta"), {
    dayFrom: "2027-01-09T00:00:00.000Z",
    dayTo: "2027-01-10T00:00:00.000Z",
    expiresAt: "2027-01-10T17:00:00.000Z",
  });
  assert.equal(schedule("2027-01-09T12:00:00.000Z", null, "Asia/Jakarta").expiresAt, "2027-01-09T17:00:00.000Z");
});

test("slug", () => assert.equal(slugify("  Open Mic: Café! "), "open-mic-cafe"));

test("hanya alamat video YouTube yang diterima", () => {
  for (const url of ["https://youtu.be/aqz-KE-bpKQ", "https://www.youtube.com/watch?v=aqz-KE-bpKQ&t=5", "https://youtube.com/shorts/aqz-KE-bpKQ"]) assert.equal(youtubeId(url), "aqz-KE-bpKQ", url);
  for (const url of ["http://youtu.be/aqz-KE-bpKQ", "https://youtube.com.evil.test/watch?v=aqz-KE-bpKQ", "https://youtu.be/pendek", "javascript:alert(1)"]) assert.equal(youtubeId(url), "", url);
});
