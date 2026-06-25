// Package quantcone holds QuantCone-specific brand & runtime constants.
//
// All QuantCone customization MUST live in dedicated `quantcone/` namespaces
// (see CUSTOMIZE.md) so that we can sync upstream new-api without conflicts.
package quantcone

// Brand identifiers — used by emails, console footer, and OG meta.
const (
	BrandName       = "量子光锥"
	BrandNameEn     = "QuantCone"
	BrandTagline    = "让企业 AI 真正用起来"
	BrandWebsite    = "https://quantcone.ai"
	BrandConsoleURL = "https://console.quantcone.ai"
	BrandSupport    = "support@quantcone.ai"
	BrandBusiness   = "bd@quantcone.ai"
)

// AccentColor — primary brand color, mirrors quantcone-official site.
const AccentColor = "#1a7f37"

// AGPLv3 attribution — required by new-api's NOTICE/LICENSE.
// Render this string at console footer & about pages.
const UpstreamAttribution = "Frontend design and development by New API contributors."
