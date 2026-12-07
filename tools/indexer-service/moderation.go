package main

import "fmt"

// applyModeration applies a moderation call of the realm. It reports whether the call is one; the
// caller holds the lock.
func (ix *index) applyModeration(c call) (handled bool, err error) {
	switch c.Func {
	case "Block":
		// Block(addr): the caller blocks addr, and the realm ends the follows between them, both
		// ways, even when addr was already blocked.
		if len(c.Args) < 1 {
			return true, fmt.Errorf("%s: missing addr", c.Func)
		}
		who := c.Args[0]
		blocked, ok := ix.blocks[c.Caller]
		if !ok {
			blocked = make(map[string]bool)
			ix.blocks[c.Caller] = blocked
		}
		blocked[who] = true
		if userPosts, ok := ix.userPosts[who]; ok {
			delete(userPosts.followers, c.Caller)
		}
		if userPosts, ok := ix.userPosts[c.Caller]; ok {
			delete(userPosts.followers, who)
		}
		return true, nil

	case "Unblock":
		// Unblock(addr) lifts the block; the follows are not restored.
		if len(c.Args) < 1 {
			return true, fmt.Errorf("%s: missing addr", c.Func)
		}
		delete(ix.blocks[c.Caller], c.Args[0])
		return true, nil
	}
	return false, nil
}

// isBlocked reports whether blocker blocks who. The caller holds the lock.
func (ix *index) isBlocked(blocker, who string) bool {
	return ix.blocks[blocker][who]
}
