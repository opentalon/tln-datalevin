package tlndatalevin_test

import (
	"testing"

	tlndatalevin "github.com/opentalon/tln-datalevin"
	"github.com/opentalon/tln-language/pkg/tln"
)

func TestFactory_RequiresURL(t *testing.T) {
	if _, err := tlndatalevin.Factory(tln.ConnectorSpec{Name: "datalevin"}); err == nil {
		t.Fatal("expected an error when url is missing")
	}
}

func TestFactory_BuildsStore(t *testing.T) {
	store, err := tlndatalevin.Factory(tln.ConnectorSpec{
		Name: "datalevin", Config: map[string]string{"url": "http://localhost:8898"},
	})
	if err != nil {
		t.Fatalf("factory: %v", err)
	}
	if store == nil {
		t.Fatal("factory returned nil store")
	}
}
