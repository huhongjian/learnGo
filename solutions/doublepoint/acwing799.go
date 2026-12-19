package doublepoint

import "fmt"

// AcWing799
// 799. 最长连续不重复子序列
func AcWing799() {
	var n int
	fmt.Scanf("%d", &n)
	q := make([]int, n+1)
	// 每个数出现的次数
	// 起到一个map的作用
	s := make([]int, n+1)
	for i := 1; i <= n; i++ {
		fmt.Scanf("%d", &q[i])
	}
	res := 0
	// [j,i]
	// j的含义有点抽象，i为终点，j往左边最远能到什么地方
	// i越大，j也越大，满足一定的单调性
	for i, j := 0, 0; i < n; i++ {
		// q[i]是新加入的数字
		s[q[i]]++
		// s[q[i]] > 1说明q[i]重复
		for j < i && s[q[i]] > 1 {
			s[q[j]]--
			j++
		}
		// max
		if res < i-j+1 {
			res = i - j + 1
		}
	}
	fmt.Println(res)
}
