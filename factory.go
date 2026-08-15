package tlndatalevin

import (
	"fmt"

	"github.com/opentalon/tln-language/pkg/tln"
)

// Factory builds the Datalevin FactStore client from a store config, so
// datalevin can be selected as "the store" from a project's config/store.tln
// (ADR 0013), the same way tln-db is:
//
//	# mod.tln
//	plugin "datalevin" "v0.1.0" store
//	# config/store.tln
//	store datalevin { url env "DATALEVIN_URL" }   # e.g. http://localhost:8898
//
// datalevin is a sidecar: the Clojure/JVM `datalevin-server` runs separately and
// speaks HTTP; this is only the client.
func Factory(spec tln.ConnectorSpec) (tln.FactStore, error) {
	url := spec.Config["url"]
	if url == "" {
		return nil, fmt.Errorf("tln-datalevin: store %q requires a `url` (e.g. http://localhost:8898)", spec.Name)
	}
	c := NewClient(url)
	if tenant := spec.Config["tenant"]; tenant != "" {
		c = c.WithTenant(tenant)
	}
	return c, nil
}

// The client implements the FactStore SPI.
var _ tln.FactStore = (*Client)(nil)
