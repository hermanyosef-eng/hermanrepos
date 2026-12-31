package models

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestLangkahKomplain(t *testing.T) {
	c := Complaint{Status: ComplaintOpen, ProposedAmount: 80, ProposedBy: ByCustomer, MaxAmount: 100}
	_, ok := c.Apply(ByCustomer, ComplaintReply{Action: "ACCEPT"})
	assert.False(t, ok, "tawaran sendiri tidak bisa diterima")
	_, ok = c.Apply(ByOwner, ComplaintReply{Action: "COUNTER", Amount: 101})
	assert.False(t, ok, "melebihi bagian owner")
	_, ok = c.Apply(ByOwner, ComplaintReply{Action: "WITHDRAW"})
	assert.False(t, ok)
	next, ok := c.Apply(ByOwner, ComplaintReply{Action: "COUNTER", Amount: 40})
	assert.True(t, ok)
	agreed, ok := next.Apply(ByCustomer, ComplaintReply{Action: "ACCEPT"})
	assert.True(t, ok)
	assert.Equal(t, ComplaintAgreed, agreed.Status)
	assert.EqualValues(t, 40, agreed.ProposedAmount)
	_, ok = agreed.Apply(ByOwner, ComplaintReply{Action: "COUNTER", Amount: 10})
	assert.False(t, ok, "sudah sepakat")
}
