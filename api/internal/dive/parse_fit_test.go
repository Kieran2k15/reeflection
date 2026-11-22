package dive

import (
	"os"
	"path/filepath"
	"testing"
)

func TestParseFITNDLAndPPO2(t *testing.T) {

	data, err := os.ReadFile(filepath.Join("testdata", "24583342849_ACTIVITY.fit"))
	if err != nil {
		t.Skip("testdata/24583342849_ACTIVITY.fit not present")
	}

	dives, err := ParseFile(FormatFIT, data)
	if err != nil {
		t.Fatal(err)
	}

	var withNDL int
	var maxPPO2 float64
	for _, s := range dives[0].Samples {
		if s.NDLSeconds != nil {
			withNDL++
		}
		if s.PPO2Bar != nil {
			maxPPO2 = max(maxPPO2, *s.PPO2Bar)
		}
	}

	if withNDL == 0 {
		t.Error("no samples with NDL")
	}
	if maxPPO2 != 0.42 {
		t.Errorf("max PPO2 %v bar, want 0.42", maxPPO2)
	}
}
