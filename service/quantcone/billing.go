// Package quantcone holds QuantCone-specific business logic, deliberately
// separated from new-api's `service/` to make sync-from-upstream painless.
package quantcone

// ServiceFeeRate is the surcharge applied on top of upstream model pricing
// for SaaS top-ups. 5% as defined in the public pricing page.
//
// TODO(step-6): wire this into the top-up flow. The current new-api billing
// path will be wrapped, not replaced, so upstream upgrades remain trivial.
const ServiceFeeRate = 0.05

// EffectiveCredit returns the wallet credit a user receives after the
// QuantCone service fee is deducted from a top-up amount.
// Pure function so it is trivial to unit-test.
func EffectiveCredit(topupAmount float64) float64 {
	if topupAmount <= 0 {
		return 0
	}
	return topupAmount * (1 - ServiceFeeRate)
}
