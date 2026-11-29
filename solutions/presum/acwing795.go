package presum

import "fmt"

// AcWing795
// 795. 前缀和
func AcWing795() {
	var n, m int
	fmt.Scanf("%d%d", &n, &m)
	a := make([]int, n+1)
	s := make([]int, n+1)
	// 下标从1开始，s[0]=0
	// 这样所有的区间和都可以表示为：s[r]-s[l-1]，不需要写特判
	for i := 1; i <= n; i++ {
		fmt.Scanf("%d", &a[i])
	}

	for i := 1; i <= n; i++ {
		s[i] = s[i-1] + a[i] // 前缀和的初始化
	}

	for ; m > 0; m-- {
		var l, r int
		fmt.Scanf("%d%d", &l, &r)
		fmt.Printf("%d\n", s[r]-s[l-1]) // 区间和的计算
	}
}
