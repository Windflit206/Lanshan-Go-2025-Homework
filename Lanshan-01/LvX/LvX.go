package main

import "fmt"

//不断让用火狐输入整数
//且输入0时退出

func average(sum int, count int) float64 {
	return float64(sum) / float64(count)
}
func main() {
	var sum, count, num int
	for {
		fmt.Println("请输入一个整数（输入0结束）:")
		fmt.Scan(&num)

		if num == 0 {
			break
		}
		sum += num
		count++
	}

	result := average(sum, count)
	if result >= 60 {
		fmt.Println("平均成绩为：", result, "，成绩合格")
	} else {
		fmt.Println("平均成绩为：", result, "，成绩不合格")
	}

}
