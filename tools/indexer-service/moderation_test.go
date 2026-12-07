package main

import "testing"

func TestBlockEndsFollowsBothWays(t *testing.T) {
	ix := newIndex(testRealm)
	mustApply(t, ix, call{Func: "Follow", Caller: alice, Args: []string{bob}, Data: postID("1")})
	mustApply(t, ix, call{Func: "Follow", Caller: bob, Args: []string{alice}, Data: postID("1")})
	mustApply(t, ix, call{Func: "Block", Caller: alice, Args: []string{bob}, Data: "\n\n"})
	mustApply(t, ix, call{Func: "PostMessage", Caller: alice, Data: postID("2")})
	mustApply(t, ix, call{Func: "PostMessage", Caller: bob, Data: postID("3")})

	if got := homeIDs(t, ix, alice); !equalIDs(got, []uint64{2}) {
		t.Errorf("alice's home posts = %v, want [2]", got)
	}
	if got := homeIDs(t, ix, bob); !equalIDs(got, []uint64{3}) {
		t.Errorf("bob's home posts = %v, want [3]", got)
	}
}

func TestBlockWithoutFollowsAndTwiceIsHarmless(t *testing.T) {
	ix := newIndex(testRealm)
	mustApply(t, ix, call{Func: "Follow", Caller: carol, Args: []string{bob}, Data: postID("1")})
	mustApply(t, ix, call{Func: "Block", Caller: alice, Args: []string{bob}, Data: "\n\n"})
	mustApply(t, ix, call{Func: "Block", Caller: alice, Args: []string{bob}, Data: "\n\n"})
	mustApply(t, ix, call{Func: "PostMessage", Caller: bob, Data: postID("2")})

	if got := homeIDs(t, ix, carol); !equalIDs(got, []uint64{2}) {
		t.Errorf("carol's home posts = %v, want [2]", got)
	}
	if !ix.isBlocked(alice, bob) {
		t.Error("alice does not block bob")
	}
	if ix.isBlocked(bob, alice) {
		t.Error("bob blocks alice")
	}
}

func TestBlockAfterBlockerFollowedAgain(t *testing.T) {
	ix := newIndex(testRealm)
	mustApply(t, ix, call{Func: "PostMessage", Caller: bob, Data: postID("1")})
	mustApply(t, ix, call{Func: "Block", Caller: alice, Args: []string{bob}, Data: "\n\n"})
	// The realm lets the blocker follow the account they block.
	mustApply(t, ix, call{Func: "Follow", Caller: alice, Args: []string{bob}, Data: postID("1")})
	mustApply(t, ix, call{Func: "Block", Caller: alice, Args: []string{bob}, Data: "\n\n"})
	mustApply(t, ix, call{Func: "PostMessage", Caller: bob, Data: postID("2")})

	if got := homeIDs(t, ix, alice); len(got) != 0 {
		t.Errorf("alice's home posts = %v, want none", got)
	}
}

func TestUnblock(t *testing.T) {
	ix := newIndex(testRealm)
	mustApply(t, ix, call{Func: "Follow", Caller: alice, Args: []string{bob}, Data: postID("1")})
	mustApply(t, ix, call{Func: "Block", Caller: alice, Args: []string{bob}, Data: "\n\n"})
	mustApply(t, ix, call{Func: "Unblock", Caller: alice, Args: []string{bob}, Data: "\n\n"})
	mustApply(t, ix, call{Func: "PostMessage", Caller: bob, Data: postID("2")})

	if ix.isBlocked(alice, bob) {
		t.Error("alice still blocks bob")
	}
	// Unblocking does not restore the follow.
	if got := homeIDs(t, ix, alice); len(got) != 0 {
		t.Errorf("alice's home posts = %v, want none", got)
	}
}

func TestReplyToBlockerIsNotNotified(t *testing.T) {
	ix := newIndex(testRealm)
	mustApply(t, ix, call{Func: "PostMessage", Caller: bob, Data: postID("1")})
	mustApply(t, ix, call{Func: "Block", Caller: bob, Args: []string{alice}, Data: "\n\n"})
	// The realm refuses this reply today: the index guards the notification anyway.
	if reply := mustApply(t, ix, call{Func: "PostReply", Caller: alice, Args: []string{bob, "1", "1", "hi"}, Data: postID("2")}); reply != nil {
		t.Errorf("reply to the blocker = %+v, want none", reply)
	}

	mustApply(t, ix, call{Func: "Unblock", Caller: bob, Args: []string{alice}, Data: "\n\n"})
	reply := mustApply(t, ix, call{Func: "PostReply", Caller: alice, Args: []string{bob, "1", "1", "hi again"}, Data: postID("3")})
	if reply == nil || reply.RecipientAddr != bob {
		t.Errorf("reply after unblocking = %+v, want recipient %s", reply, bob)
	}
}

func TestBlockMissingAddrIsAnError(t *testing.T) {
	ix := newIndex(testRealm)
	for _, fn := range []string{"Block", "Unblock"} {
		if _, err := ix.apply(call{Func: fn, Caller: alice, Data: "\n\n"}); err == nil {
			t.Errorf("%s without an address: no error", fn)
		}
	}
}
