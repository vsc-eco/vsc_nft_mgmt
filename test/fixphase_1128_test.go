package contract_test

import (
	"encoding/json"
	"testing"

	stateEngine "vsc-node/modules/state-processing"
)

// NEW-GW-3 contract sibling (fix 11.3b): a POSTING-only call cannot act as the
// contract owner (add_market) or as a collection creator.
func TestFix1128_PostingOnlyCannotActAsTheAccount(t *testing.T) {
	ct := SetupContractTest()
	res := ct.Call(stateEngine.TxVscCallContract{
		Caller: "hive:contractowner",
		Self: stateEngine.TxSelf{TxId: "posting-add-market", BlockId: "block1", Timestamp: "2025-09-03T00:00:00",
			RequiredAuths: []string{}, RequiredPostingAuths: []string{"hive:contractowner"}},
		ContractId: ContractID, Action: "add_market", Payload: json.RawMessage("vscxyz"), RcLimit: 10000,
	})
	if res.Success {
		t.Fatal("a posting-only add_market acted as the owner")
	}
	CallContract(t, ct, "add_market", []byte("vscxyz"), nil, "hive:contractowner", true, uint(100_000_000), "")
}
