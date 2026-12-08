import assert from "node:assert/strict";
import { test } from "node:test";
import { GNODEV_TEST1, guestFeedAddress } from "../guest-feed.ts";

test("a network with a guest feed account uses it", () => {
  assert.equal(
    guestFeedAddress({ guestFeed: "g1hgtc8gdlz0d4s22qes5fs5aszcp6w7u2h3y298" }),
    "g1hgtc8gdlz0d4s22qes5fs5aszcp6w7u2h3y298"
  );
});

test("a network without one, as a stored custom network, uses gnodev's test1", () => {
  assert.equal(guestFeedAddress({}), "g1jg8mtutu9khhfwc4nxmuhcpftf0pajdhfvsqf5");
  assert.equal(GNODEV_TEST1, "g1jg8mtutu9khhfwc4nxmuhcpftf0pajdhfvsqf5");
});
