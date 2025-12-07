package main

import "fmt"

func main() {
	a := []int{5, 1, 2, 5}
	b := []int{4, 2, 5, 1, 1, 2}

	uniqA := []int{}
	uniqB := []int{}
	intersection := []int{}
	all := []int{}
	uniqAll := []int{}

	// цикл для возвращения уникальных значений слайса A
	for i := 0; i < len(a); i++ {
		already := false
		for j := 0; j < len(uniqA); j++ {
			if a[i] == uniqA[j] {
				already = true
				break
			}
		}
		if !already {
			uniqA = append(uniqA, a[i])
		}
	}

	// цикл для возращения уникальных значений слайса B
	for i := 0; i < len(b); i++ {
		already := false
		for j := 0; j < len(uniqB); j++ {
			if b[i] == uniqB[j] {
				already = true
				break
			}
		}
		if !already {
			uniqB = append(uniqB, b[i])
		}
	}

	fmt.Println(uniqA, uniqB)

	//нахождение пересечения
	for i := 0; i < len(uniqA); i++ {
		for j := 0; j < len(uniqB); j++ {
			if uniqA[i] == uniqB[j] {
				intersection = append(intersection, uniqA[i])
				break
			}
		}
	}

	fmt.Println(intersection)

	//все уникальные значения из а и б (сначала я склеиваю слайсы в один)
	for i := 0; i < len(uniqA); i++ {
		all = append(all, uniqA[i])
	}

	for i := 0; i < len(uniqB); i++ {
		all = append(all, uniqB[i])
	}

	//теперь достаю только уникальные значения из склеиного слайса в один только с уникальными значениями
	for i := 0; i < len(all); i++ {
		already := false
		for j := 0; j < len(uniqAll); j++ {
			if uniqAll[j] == all[i] {
				already = true
				break
			}
		}
		if !already {
			uniqAll = append(uniqAll, all[i])
		}
	}

	fmt.Println(uniqAll)
}
