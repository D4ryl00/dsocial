package main

import (
	"testing"

	"go.uber.org/zap"
)

// The tx-indexer's pkg_path filter lets other transactions through (seen on onyx-1 with
// gnolang/tx-indexer 0852288): only the realm's calls must be indexed.
func TestApplyTxIgnoresOtherRealms(t *testing.T) {
	s := &indexerService{logger: zap.NewNop(), realm: testRealm, replies: newHub[*postReply](zap.NewNop(), "StreamPostReply"), reports: newHub[*report](zap.NewNop(), "StreamReport")}
	ix := newIndex(testRealm)

	callIn := func(pkgPath, fn string, args ...string) []CallInfoMessagesTransactionMessage {
		return []CallInfoMessagesTransactionMessage{{
			Value: &CallInfoMessagesTransactionMessageValueMsgCall{Pkg_path: pkgPath, Func: fn, Caller: alice, Args: args},
		}}
	}
	none := CallInfoResponseTransactionResponse{Data: "\n\n"}

	s.applyTx(ix, txPosition{}, callIn(testRealm, "Follow", bob), CallInfoResponseTransactionResponse{Data: postID("1")}, false)
	// Another realm's Unfollow, and a message the tx-indexer can't decode.
	s.applyTx(ix, txPosition{}, callIn("gno.land/r/someone/social", "Unfollow", bob), none, false)
	s.applyTx(ix, txPosition{}, []CallInfoMessagesTransactionMessage{{Value: &CallInfoMessagesTransactionMessageValueUnexpectedMessage{}}}, none, false)

	mustApply(t, ix, call{Func: "PostMessage", Caller: bob, Data: postID("2")})
	if got := homeIDs(t, ix, alice); !equalIDs(got, []uint64{2}) {
		t.Errorf("alice's home posts = %v, want [2]: another realm's Unfollow was applied", got)
	}
}

func TestApplyTxPublishesOnlyNewReports(t *testing.T) {
	s := &indexerService{logger: zap.NewNop(), realm: testRealm, replies: newHub[*postReply](zap.NewNop(), "StreamPostReply"), reports: newHub[*report](zap.NewNop(), "StreamReport")}
	ix := newIndex(testRealm)
	reports, unsubscribe := s.reports.subscribe()
	defer unsubscribe()

	report := func(reason string) []CallInfoMessagesTransactionMessage {
		return []CallInfoMessagesTransactionMessage{{
			Value: &CallInfoMessagesTransactionMessageValueMsgCall{Pkg_path: testRealm, Func: "ReportAccount", Caller: alice, Args: []string{bob, reason, ""}},
		}}
	}
	none := CallInfoResponseTransactionResponse{Data: "\n\n"}
	s.applyTx(ix, txPosition{}, report("spam"), none, false)
	s.applyTx(ix, txPosition{}, report("hate"), none, true)

	select {
	case r := <-reports:
		if r.Reason != "hate" {
			t.Errorf("got the report %+v, want the new one (hate)", r)
		}
	default:
		t.Fatal("the new report was not published")
	}
	select {
	case r := <-reports:
		t.Errorf("got a second report: %+v", r)
	default:
	}
}
