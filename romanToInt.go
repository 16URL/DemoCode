func romanToInt(s string) int {
	var inp []rune
	for _, r := range s {
		inp = append(inp, r)
	}

	n := len(inp)

	sum := 0
	for x := 0; x < n; x++ {
		if x+1 < n {
			if inp[x] == 'I' && inp[x+1] == 'V' {
				sum += 4
				x++
				continue
			}
			if inp[x] == 'I' && inp[x+1] == 'X' {
				sum += 9
				x++
				continue
			}
			if inp[x] == 'X' && inp[x+1] == 'L' {
				sum += 40
				x++
				continue
			}
			if inp[x] == 'X' && inp[x+1] == 'C' {
				sum += 90
				x++
				continue
			}
			if inp[x] == 'C' && inp[x+1] == 'D' {
				sum += 400
				x++
				continue
			}
			if inp[x] == 'C' && inp[x+1] == 'M' {
				sum += 900
				x++
				continue
			}
		}
		if inp[x] == 'I' {
			sum += 1
		} else if inp[x] == 'V' {
			sum += 5
		} else if inp[x] == 'X' {
			sum += 10
		} else if inp[x] == 'L' {
			sum += 50
		} else if inp[x] == 'C' {
			sum += 100
		} else if inp[x] == 'D' {
			sum += 500
		} else if inp[x] == 'M' {
			sum += 1000
		}
	}
	return sum
}