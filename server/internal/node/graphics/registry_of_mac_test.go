package graphics

import "testing"

const (
	appleChip = `+-o AGXAcceleratorExample  <class AGXAcceleratorExample, id 0x100000abc, registered, matched, active, busy 0 (0 ms), retain 60>
    {
      "gpu-core-count" = 12
      "model" = "Apple M9"
      "PerformanceStatistics" = {"In use system memory (driver)"=0,"Alloc system memory"=3000000000,"Tiler Utilization %"=1,"recoveryCount"=0,"lastRecoveryTime"=0,"Renderer Utilization %"=1,"TiledSceneBytes"=2000000,"Device Utilization %"=1,"SplitSceneCount"=0,"Allocated PB Size"=50000000,"In use system memory"=300000000}
    }

`
	olderMac = `+-o IntelAccelerator  <class IntelAccelerator, id 0x100000abd, registered, matched, active, busy 0 (0 ms), retain 9>
    {
      "PerformanceStatistics" = {"Device Utilization %"=12}
    }

+-o AMDRadeonX6000_Example  <class AMDRadeonX6000_Example, id 0x100000abe, registered, matched, active, busy 0 (0 ms), retain 9>
    {
      "IOClass" = "AMDRadeonX6000_Example"
    }

`
)

func TestReadsTheRegistryOfAMac(t *testing.T) {
	t.Parallel()
	chip := readMacRegistry(appleChip)
	if len(chip) != 1 || chip[0].Name != "Apple M9" || *chip[0].BusyPercent != 1 || chip[0].Memory != nil {
		t.Errorf("the chip of Apple is %+v", chip)
	}
	older := readMacRegistry(olderMac)
	if len(older) != 2 {
		t.Fatalf("the older Mac has %+v", older)
	}
	if older[0].Name != "Intel" || *older[0].BusyPercent != 12 {
		t.Errorf("the first card is %+v", older[0])
	}
	if older[1].Name != "AMD" || older[1].BusyPercent != nil {
		t.Errorf("a card that says nothing is %+v", older[1])
	}
	for _, silent := range []string{"", "ioreg: error: can't find class\n"} {
		if cards := readMacRegistry(silent); len(cards) != 0 {
			t.Errorf("%q counts as %+v", silent, cards)
		}
	}
}
