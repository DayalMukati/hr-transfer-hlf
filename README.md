# hr-transfer-hlf

Solution repository for the **Beneficiary Registry & Fund Transfer** Hyperledger
Fabric chaincode challenge (NPCI / HackerRank, Intermediate).

Standard Fabric **test-network** plus a chaincode skeleton at
[`chaincode/transfer.go`](chaincode/transfer.go). Cloned into the candidate's
environment by the HackerRank Setup Script (via [`setup.sh`](setup.sh)).

## Candidate task
1. Implement the functions in `chaincode/transfer.go`.
2. Deploy: `cd test-network && ./network.sh deployCC -ccn transfercc -ccp ../chaincode -ccl go`
3. Create acc1 (1000) and acc2 (500), then transfer 300 from acc1 to acc2 (=> 700 / 800).

---

Authored by **Dayal Mukati** — [dayalmukati.com](https://dayalmukati.com)
