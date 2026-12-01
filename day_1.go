package main

//func day1_solution(input []int) int {
//
//	// have a map, key is number, value is how many times found
//	// check top 3 values
//	// store top 3 values somewhere
//	m := make(map[int]int)
//	for i := 0; i < len(input); i++ {
//		if curr, exists := m[input[i]]; exists {
//			m[input[i]] += curr
//		} else {
//			m[input[i]] = 1
//		}
//	}
//	//var first, second, third int
//	// result = f * s * t
//	// another map of 1,2,3
//	//[100:16 101:8 104:16 105:8 107:8
//	// set values which only have a higher count, so store lowest key to remove it
//	// 2, 3, 5    <- 4
//	// l = 2: put 4, but 4 is not the lowest
//	// sum was 10 - 2 = 8
//	res := make(map[int]int)
//	var lowest_k int
//	var lowest_v int
//
//	count := 0
//	var first_k int
//	var second_k int
//	var third_k int
//
//	for k, v := range m {
//		if count == 0 {
//			first_k = k
//			lowest_k = k
//			lowest_v = v
//		} else if count == 1 {
//			second_k = k
//			if v < lowest_v {
//				lowest_v = v
//				lowest_k = second_k
//			}
//		} else if count == 2 {
//			third_k = k
//			if v < lowest_v {
//				lowest_v = v
//				lowest_k = third_k
//			}
//		}
//		if count < 3 {
//			count++
//		} else {
//			// we have the true lowest
//			if v > lowest_v {
//				// replace
//				lowest_v = v
//				lowest_k = k
//				if
//
//			}
//		}
//
//		//lowest_v := res[lowest_k]
//		//if v > lowest_v {
//		//	res[lowest_k] = v
//		//	// find lowest again
//		//
//		//}
//		//if len(res) < 3 {
//		//	res[k] = v
//		//}
//
//	}
//
//	//fmt.Println(m)
//
//	return 0
//}

func day1Solution(input []int) int { // part1 btw
	// count how many times each id appears
	counts := make(map[int]int)
	for i := 0; i < len(input); i++ {
		// a missing id starts at 0, so its first occurrence becomes 1
		counts[input[i]]++
	}

	type candidate struct { // id + frequency
		id    int
		count int
	}

	// check for lowest
	better := func(a, b candidate) bool {
		if a.count == b.count {
			return a.id < b.id
		}
		return a.count > b.count
	}

	var first, second, third candidate

	// place eachh on right rank
	for id, count := range counts {
		curr := candidate{id: id, count: count}
		// for first matchings only
		switch {
		case better(curr, first):
			// curr takes first, old first and second each move down
			first, second, third = curr, first, second
		case better(curr, second):
			// first stays, curr takes second and the old second takes third
			second, third = curr, second
		case better(curr, third):
			// only third changes, if no case matches, all three stay as they are
			third = curr
		}
	}

	return first.id * second.id * third.id
}

func day1_least_three(input []int) int {
	counts := make(map[int]int)
	for i := 0; i < len(input); i++ {
		counts[input[i]]++
	}

	type candidate struct {
		id    int
		count int
	}

	comesBefore := func(a, b candidate) bool {
		if b.count == 0 {
			return true
		}
		if a.count == b.count {
			return a.id < b.id
		}
		return a.count < b.count
	}

	var first, second, third candidate

	for id, count := range counts {
		current := candidate{id: id, count: count}

		switch {
		case comesBefore(current, first):
			first, second, third = current, first, second
		case comesBefore(current, second):
			second, third = current, second
		case comesBefore(current, third):
			third = current
		}
	}
	//fmt.Println(first.id, second.id, third.id)
	return first.id * second.id * third.id
}
