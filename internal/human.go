package ls

import "strconv"

// humanUnits are the suffixes of the sizes printed by -h. A size is divided by
// 1024 once for each step: K is 1024 bytes, M is 1024*1024 bytes, and so on.
const humanUnits = "KMGTPE"

// humanSize writes a size the way ls -h does: "1023", "1.0K", "9.5K", "10K",
// "977K", "1.0M"...
//
//   - below 1024 the size is a plain number of bytes;
//   - above, it is written with the biggest unit that keeps the number under 1024;
//   - a number under 10 has one decimal ("1.5K"), a bigger one has none ("12K");
//   - the number is always rounded UP, never down: 1025 bytes are "1.1K".
func humanSize(size int64) string {
	if size < 1024 {
		return strconv.FormatInt(size, 10)
	}

	// Find the unit: the biggest power of 1024 that is not above size.
	unit := int64(1024)
	exp := 0 // index in humanUnits
	for exp < len(humanUnits)-1 && size/unit >= 1024 {
		unit *= 1024
		exp++
	}

	whole := size / unit
	rest := size % unit // what is left, smaller than unit

	// Under 10, keep one decimal. We want rest*10/unit rounded up. The unit is
	// a power of two, so we use rest*5/(unit/2): it gives the same number
	// and cannot overflow, because rest is smaller than 2^60.
	if whole < 10 {
		half := unit / 2
		tenths := whole*10 + (rest*5+half-1)/half
		if tenths < 100 {
			return strconv.FormatInt(tenths/10, 10) + "." + strconv.FormatInt(tenths%10, 10) + string(humanUnits[exp])
		}
		return "10" + string(humanUnits[exp]) // 9.99K rounds up to 10K
	}

	// 10 or more: no decimal, rounded up.
	if rest > 0 {
		whole++
	}
	if whole >= 1024 && exp < len(humanUnits)-1 {
		// 1023.9K rounds up to 1024K, which is written 1.0M.
		return "1.0" + string(humanUnits[exp+1])
	}
	return strconv.FormatInt(whole, 10) + string(humanUnits[exp])
}
