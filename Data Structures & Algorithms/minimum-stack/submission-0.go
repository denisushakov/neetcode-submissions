type Node struct {
	value int
	minValue int
}

type MinStack struct {
	stack []Node
}

func Constructor() MinStack {
	return MinStack{stack: make([]Node, 0)}
}

func (this *MinStack) Push(val int) {
	if len(this.stack) == 0 {
		this.stack = append(this.stack, Node{value: val, minValue: val})
		return
	}

	minValue := this.stack[len(this.stack)-1].minValue
	this.stack = append(this.stack, Node{value: val, minValue: min(val, minValue)})
}

func (this *MinStack) Pop() {
	this.stack = this.stack[:len(this.stack)-1]
}

func (this *MinStack) Top() int {
	return this.stack[len(this.stack)-1].value
}

func (this *MinStack) GetMin() int {
	return this.stack[len(this.stack)-1].minValue
}
