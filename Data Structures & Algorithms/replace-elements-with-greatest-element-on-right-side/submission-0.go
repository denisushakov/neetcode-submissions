func replaceElements(arr []int) []int {
	gr := -1
	for i := len(arr)-1; i >= 0; i-- {
		cur := arr[i]
		arr[i] = gr
		gr = max(gr, cur)
	}
	return arr
}
