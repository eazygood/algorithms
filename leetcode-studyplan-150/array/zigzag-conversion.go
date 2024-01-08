package array

import "strings"

func convert2(s string, numRows int) string {
	if numRows == 1 {
		return s
	}

	var res strings.Builder

	for r := 0; r < numRows; r++ {
		incr := 2 * (numRows - 1)
		for i := r; i < len(s); i += incr {
			res.WriteByte(s[i])

			if r > 0 && r < numRows-1 && i+incr-2*r < len(s) {
				res.WriteByte(s[i+incr-2*r])
			}
		}
	}

	return res.String()
}

func convert(s string, numRows int) string {
	if numRows == 1 {
		return s
	}
	rows := make([]strings.Builder, numRows+1)

	idx := 0

	for idx < len(s) {
		for i := 0; i < numRows && idx < len(s); i++ {
			rows[i].WriteByte(s[idx])
			idx++
		}

		for j := numRows - 2; 0 < j && idx < len(s); j-- {
			rows[j].WriteByte(s[idx])
			idx++
		}
	}

	var zigzag strings.Builder

	for _, r := range rows {
		zigzag.WriteString(r.String())
	}

	return zigzag.String()
}
