package presum

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

// 插入函数
func insert(b []int, l, r, c int) {
	b[l] += c
	b[r+1] -= c
}

var scanner *bufio.Scanner

// AcWing797
// 797. 差分
func AcWing797() {
	var n, m int
	scanner = bufio.NewScanner(os.Stdin)
	bs := make([]byte, 20000*1024)
	scanner.Buffer(bs, len(bs))

	nm := readLine()
	n, m = nm[0], nm[1]
	a := readLine()
	b := make([]int, n+2) // 差分数组，其实不用+2，直接开一个大的数组就行
	for i := 0; i < n; i++ {
		if len(a) == n {
			insert(b, i+1, i+1, a[i]) // 构造原数组，插入原数组的n个数
		}
	}

	// 接下来输入m个操作，每个操作包含三个整数l, r, c，表示将序列中[l, r]之间的每个数加上c
	for i := 0; i < m; i++ {
		l := readLine()
		if len(l) == 3 {
			insert(b, l[0], l[1], l[2])
		}
	}

	// 输出进行完所有操作后的序列
	for i := 1; i <= n; i++ {
		b[i] += b[i-1] // 即对差分数组求一遍前缀和
		fmt.Printf("%d ", b[i])
	}

}

func readLine() []int {
	scanner.Scan()
	line := strings.Split(strings.TrimSpace(scanner.Text()), " ")

	res := make([]int, len(line))
	for i, num := range line {
		x, _ := strconv.Atoi(num)
		res[i] = x
	}
	return res
}
