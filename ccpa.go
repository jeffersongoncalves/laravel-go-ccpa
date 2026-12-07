// Package ccpa is the CCPA/CPRA (California Consumer Privacy Act) core for Laravel for Go, on the
// laravel-go-privacy engine: personal and sensitive personal information, the statutory
// categories of personal information, and whether a column is sold or shared, typed on each
// column; and the engine keyed with CCPA_HASH_KEY.
//
// Inventory, export, anonymization, retention, the audit log and the consent ledger are the
// engine's: resolve it with privacy.From(ctx).
package ccpa

import (
	"maps"
	"slices"

	laravel "go.laravel.com"

	"github.com/jeffersongoncalves/laravel-go-privacy"
)

// DataCategory is a personal information category.
type DataCategory string

const (
	// Personal is personal information (Cal. Civ. Code §1798.140(v)).
	Personal DataCategory = "personal"
	// Sensitive is sensitive personal information (§1798.140(ae)): government identifiers,
	// account log-in with credentials, financial account with access codes, precise geolocation,
	// racial or ethnic origin, religion, union membership, private communications, genetic,
	// biometric, health, sex life or orientation.
	Sensitive DataCategory = "sensitive"
)

// PICategory is a statutory category of personal information (§1798.140(v)(1)(A)-(K)).
type PICategory string

const (
	Identifiers              PICategory = "identifiers"               // (A) name, alias, email, IP, SSN...
	CustomerRecords          PICategory = "customer_records"          // (B) §1798.80(e): signature, address, phone, bank...
	ProtectedClassifications PICategory = "protected_classifications" // (C)
	Commercial               PICategory = "commercial"                // (D) purchase history and tendencies
	Biometric                PICategory = "biometric"                 // (E)
	InternetActivity         PICategory = "internet_activity"         // (F) browsing, search, interactions
	Geolocation              PICategory = "geolocation"               // (G)
	Sensory                  PICategory = "sensory"                   // (H) audio, electronic, visual...
	Professional             PICategory = "professional"              // (I) employment-related
	Education                PICategory = "education"                 // (J) non-public education information
	Inferences               PICategory = "inferences"                // (K) profiles drawn from the above
)

// PICategories are every statutory category, in the statute's order.
var PICategories = []PICategory{Identifiers, CustomerRecords, ProtectedClassifications, Commercial, Biometric,
	InternetActivity, Geolocation, Sensory, Professional, Education, Inferences}

// ParsePICategory returns the category named value, and whether it is one.
func ParsePICategory(value string) (PICategory, bool) {
	return PICategory(value), slices.Contains(PICategories, PICategory(value))
}

// Details are the CCPA details of a column.
type Details struct {
	// Category: personal (default when empty) or sensitive.
	Category DataCategory
	// PICategory is the statutory category, for the notice at collection.
	PICategory PICategory
	// Purpose is the business or commercial purpose.
	Purpose string
	// Sold: the column is sold (§1798.140(ad)).
	Sold bool
	// Shared: the column is shared for cross-context behavioral advertising (§1798.140(ah)).
	Shared bool
}

// Describe returns f with the CCPA details (category, pi_category, purpose, sold, shared) the
// inventory (privacy:inventory) shows. Empty values are left out.
func Describe(f privacy.Field, d Details) privacy.Field {
	details := maps.Clone(f.Details)
	if details == nil {
		details = map[string]string{}
	}
	for k, v := range map[string]string{"category": string(d.Category), "pi_category": string(d.PICategory), "purpose": d.Purpose} {
		if v != "" {
			details[k] = v
		}
	}
	if d.Sold {
		details["sold"] = "true"
	}
	if d.Shared {
		details["shared"] = "true"
	}
	f.Details = details
	return f
}

// Package is the privacy engine with the hash key from CCPA_HASH_KEY (then PRIVACY_HASH_KEY,
// then APP_KEY). Register it instead of privacy.New.
type Package struct {
	configure []func(cfg *privacy.Config)
}

// New returns the package. configure runs after the env vars, as on privacy.New.
func New(configure ...func(cfg *privacy.Config)) *Package {
	return &Package{configure: configure}
}

// Register registers the privacy engine (services, migrations, privacy:* commands).
func (p *Package) Register(app *laravel.Registrar) error {
	configure := p.configure
	if key := app.Env().String("CCPA_HASH_KEY", ""); key != "" {
		configure = append([]func(cfg *privacy.Config){func(cfg *privacy.Config) { cfg.HashKey = key }}, p.configure...)
	}
	return privacy.New(configure...).Register(app)
}
