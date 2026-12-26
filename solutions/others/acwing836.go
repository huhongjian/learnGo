package others

import "fmt"

// AcWing836
// 836. 合并集合
func AcWing836() {
	var n, m int
	fmt.Scanf("%d%d", &n, &m) // 读取点的数量和操作的数量
	p := make([]int, n+1)     // 存储每个元素它的父节点
	for i := 1; i <= n; i++ { // 初始的时候每个元素就是单个的集合
		p[i] = i // 树根，父节点就是它自己
	}
	var op byte
	var x, y int
	for i := 0; i < m; i++ { // m 次操作
		fmt.Scanf("%c%d%d", &op, &x, &y)
		if op == 'M' {
			p[find(p, x)] = find(p, y)
		} else if op == 'Q' {
			if find(p, x) == find(p, y) {
				fmt.Println("Yes")
			} else {
				fmt.Println("No")
			}
		}

	}
}

// 返回 x 的祖宗节点 + 路径压缩
func find(p []int, x int) int {
	if p[x] != x { // 如果不是根节点
		p[x] = find(p, p[x]) // 就让这个节点等于它的祖宗节点
	}
	return p[x] // 最后返回它的父节点
}
