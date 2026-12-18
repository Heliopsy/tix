// SPDX-License-Identifier: AGPL-3.0-or-later

// The Activity screen's filter bar: the decisions in assets/decide.js that
// assets/activityfilter.js acts on.
import test from "node:test";
import assert from "node:assert/strict";
import { newContext, bareContext, run } from "./harness.mjs";

const { tix } = newContext();
const plain = (value) => JSON.parse(JSON.stringify(value));

test("an expression splits into words, a quoted phrase kept whole", () => {
  assert.deepEqual(plain(tix.afWords('actor:me  text:"two words" -kind:task')),
    ["actor:me", 'text:"two words"', "-kind:task"]);
  assert.deepEqual(plain(tix.afWords("")), []);
});

test("excluding a term swaps its inclusion for the negation", () => {
  assert.equal(tix.afExclude("actor:@ana kind:task", "kind:task"), "actor:@ana -kind:task");
  assert.equal(tix.afExclude("", "via:system"), "-via:system");
  assert.equal(tix.afExclude("-via:system", "via:system"), "-via:system");
  assert.equal(tix.afExclude("Project:WEB", "project:web"), "-project:web");
  assert.equal(tix.afExclude("since:7d", ""), "since:7d");
});

test("a typed search matches every word, in any case and without accents", () => {
  assert.equal(tix.afMatches("", "anything"), true);
  assert.equal(tix.afMatches("task upd", "Task update task.update"), true);
  assert.equal(tix.afMatches("TASK", "task.create"), true);
  assert.equal(tix.afMatches("ren", "René"), true);
  assert.equal(tix.afMatches("rené", "Rene"), true);
  assert.equal(tix.afMatches("task delete", "Task update"), false);
});

test("the arrow keys move through the shown options and Enter takes one", () => {
  assert.deepEqual(plain(tix.afStep("ArrowDown", 3, -1)), { act: "move", index: 0 });
  assert.deepEqual(plain(tix.afStep("ArrowDown", 3, 2)), { act: "move", index: 0 });
  assert.deepEqual(plain(tix.afStep("ArrowUp", 3, 0)), { act: "move", index: 2 });
  assert.deepEqual(plain(tix.afStep("Enter", 3, -1)), { act: "take", index: 0 });
  assert.deepEqual(plain(tix.afStep("Enter", 3, 1)), { act: "take", index: 1 });
  assert.deepEqual(plain(tix.afStep("Enter", 0, -1)), { act: "none" });
  assert.deepEqual(plain(tix.afStep("a", 3, 1)), { act: "none" });
});

test("the script stands down without its decisions", () => {
  const ctx = bareContext({ document: { addEventListener() { throw new Error("bound"); } } });
  run(ctx, "activityfilter.js");
});
