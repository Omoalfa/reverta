package documents

import (
	"fmt"
	"strconv"
	"strings"
)

var (
	small = strings.Fields("zero one two three four five six seven eight nine ten eleven twelve thirteen fourteen fifteen sixteen seventeen eighteen nineteen")
	tens  = strings.Fields("- - twenty thirty forty fifty sixty seventy eighty ninety")
)

// words spells a whole number the way contracts do: 1500000 is "one million, five hundred thousand".
func words(n int64) string {
	switch {
	case n < 20:
		return small[n]
	case n < 100:
		return join(tens[n/10], "-", n%10)
	case n < 1000:
		return join(small[n/100]+" hundred", " and ", n%100)
	}

	for _, scale := range []struct {
		size int64
		name string
	}{{1_000_000_000_000, "trillion"}, {1_000_000_000, "billion"}, {1_000_000, "million"}, {1000, "thousand"}} {
		if n >= scale.size {
			rest := n % scale.size
			separator := ", "
			if rest < 100 {
				separator = " and "
			}
			return join(words(n/scale.size)+" "+scale.name, separator, rest)
		}
	}

	return ""
}

func join(lead, separator string, rest int64) string {
	if rest == 0 {
		return lead
	}

	return lead + separator + words(rest)
}

// counted writes a number both ways, as "twenty (20) years".
func counted(n int64, one, many string) string {
	if n == 1 {
		many = one
	}

	return fmt.Sprintf("%s (%d) %s", words(n), n, many)
}

// naira writes an amount both ways, as "₦1,500,000.00 (One Million, Five Hundred Thousand Naira)".
func naira(kobo int64) string {
	spelled := words(kobo/100) + " naira"
	if kobo%100 > 0 {
		spelled += ", " + words(kobo%100) + " kobo"
	}

	return fmt.Sprintf("₦%s.%02d (%s)", grouped(kobo/100), kobo%100, capitalised(spelled))
}

// grouped writes a number with thousands separators, as "1,500,000".
func grouped(n int64) string {
	digits := strconv.FormatInt(n, 10)
	for i := len(digits) - 3; i > 0; i -= 3 {
		digits = digits[:i] + "," + digits[i:]
	}

	return digits
}

func capitalised(text string) string {
	parts := strings.Fields(text)
	for i, part := range parts {
		if part != "and" {
			parts[i] = strings.ToUpper(part[:1]) + part[1:]
		}
	}

	return strings.Join(parts, " ")
}
