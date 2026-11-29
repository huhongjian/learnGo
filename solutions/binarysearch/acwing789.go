package binarysearch

import "fmt"

// AcWing789
// 789. 数的范围
// 这个题目比较特殊的是，会同时用到两个二分查找的模板

func AcWing789() {
	var n, m int
	fmt.Scanf("%d%d", &n, &m)
	q := make([]int, n)
	for i := 0; i < n; i++ {
		fmt.Scanf("%d", &q[i])
	}

	for ; m > 0; m-- {
		var x int
		fmt.Scanf("%d", &x)
		// 二分起始坐标
		l, r := 0, n-1
		for l < r {
			mid := (l + r) / 2
			// 根据check函数的性质，根据mid边界情况，确定更新方式，确定模板
			// 如果mid在check函数中是true，答案在mid左边，mid可以是答案。那么答案在[l,mid]
			// r = mid时，求mid的时候不用+1
			if q[mid] >= x {
				r = mid
			} else {
				l = mid + 1
			}
		}
		if q[l] != x {
			fmt.Println("-1 -1")
		} else {
			fmt.Print(l, " ")
			l, r := 0, n-1
			for l < r {
				mid := (l + r + 1) / 2
				if q[mid] <= x {
					l = mid
				} else {
					r = mid - 1
				}
			}
			fmt.Println(l)
		}
	}
}
