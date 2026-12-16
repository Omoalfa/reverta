package documents

import "testing"

func TestAmountsAreWrittenBothWays(t *testing.T) {
	for kobo, want := range map[int64]string{
		150_000_000:       "₦1,500,000.00 (One Million, Five Hundred Thousand Naira)",
		2_000_000_000:     "₦20,000,000.00 (Twenty Million Naira)",
		100_105_050:       "₦1,001,050.50 (One Million, One Thousand and Fifty Naira, Fifty Kobo)",
		99_900:            "₦999.00 (Nine Hundred and Ninety-nine Naira)",
		1_200_000_000_000: "₦12,000,000,000.00 (Twelve Billion Naira)",
	} {
		if got := naira(kobo); got != want {
			t.Errorf("naira(%d) = %q, want %q", kobo, got, want)
		}
	}
}
