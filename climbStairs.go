func climbStairs(n int) int {
	// Напишите здесь свой код
	res := 0
	a := 1
	b := 2
	for i := 3; i <= n; i++ {
		a, b = b, a+b
		res = b
	}
	if n == 1 {
		res = 1
	} else if n == 2 {
		res = 2
	}
	return res
}
