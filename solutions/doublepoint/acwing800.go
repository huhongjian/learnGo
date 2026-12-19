package doublepoint

import (
	"fmt"
)

// AcWing800
// 800. 数组元素的目标和
func AcWing800() {
	// 1. 处理输入
	var n, m, x int
	fmt.Scanf("%d%d%d", &n, &m, &x)
	a := make([]int, n)
	b := make([]int, m)
	for i := 0; i < n; i++ {
		fmt.Scanf("%d", &a[i])
	}
	for i := 0; i < m; i++ {
		fmt.Scanf("%d", &b[i])
	}

	// 2.
	for i, j := 0, m-1; i < n; i++ {
		for j >= 0 && a[i]+b[j] > x {
			j--
		}
		if j >= 0 && a[i]+b[j] == x {
			fmt.Println(i, j)
		}
	}
}
