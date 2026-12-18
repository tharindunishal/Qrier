// Package units formats byte counts for people.
package units

import "fmt"

// Bytes formats n like phones and Ubuntu do: decimal units, so
// 1 MB = 1,000,000 bytes. The page's JavaScript uses the same rules.
func Bytes(n int64) string {
	if n < 1000 {
		return fmt.Sprintf("%d B", n)
	}
	v := float64(n)
	for _, unit := range []string{"KB", "MB", "GB", "TB"} {
		v /= 1000
		if v < 999.95 || unit == "TB" {
			return fmt.Sprintf("%.1f %s", v, unit)
		}
	}
	return "" // not reached
}
