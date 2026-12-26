func calPoints(operations []string) int {
	stack := make([]int, 0)
	for _, op := range operations {
        v, err := strconv.Atoi(op)
        if err != nil {
            if op == `+` {
                num := stack[len(stack)-1] + stack[len(stack)-2]
                stack = append(stack, num)
            } else if op == `D` {
                stack = append(stack, stack[len(stack)-1]*2)
            } else if op == `C` {
                stack = stack[:len(stack)-1]
            }
        } else {
            stack = append(stack, v)
        }
	}

    result := 0
    for _, num := range stack {
        result += num
    }
    return result
}