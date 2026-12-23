package withdrawnbuilds_test

import (
	"os"
	"testing"

	"github.com/nikitakarpei/yacy-rwi-node/serviceprograms/withdrawnbuilds"
)

const withdrawnBuildsPath = "../../../services/withdrawn-builds.json"

func TestTheWithdrawnBuildsOfTheServicesAreReadable(t *testing.T) {
	document, err := os.ReadFile(withdrawnBuildsPath)
	if err != nil {
		t.Fatal(err)
	}

	if _, err := withdrawnbuilds.BuildsFrom(document); err != nil {
		t.Errorf("the withdrawn builds are not readable: %v", err)
	}
}
