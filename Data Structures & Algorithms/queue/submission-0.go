type Node struct {
    Val int
    Next *Node
    Prev *Node
}

type Deque struct {
    Head *Node
    Tail *Node
}


func NewDeque() *Deque {
    head := &Node{Val: -1}
    tail := &Node{Val: -1}
    head.Next, tail.Prev = tail, head
    return &Deque{
        Head: head,
        Tail: tail,
    }
}

func (d *Deque) IsEmpty() bool {
    return d.Head.Next == d.Tail
}

func (d *Deque) Append(value int) { // -1 10 -1
    lastNode := d.Tail.Prev
    newNode := &Node{Val: value, Next: d.Tail, Prev: lastNode}
    lastNode.Next = newNode
    d.Tail.Prev = newNode
}

func (d *Deque) AppendLeft(value int) { // -1 20 10 -1
    firstNode := d.Head.Next
    newNode := &Node{Val: value, Next: firstNode, Prev: d.Head}
    firstNode.Prev = newNode
    d.Head.Next = newNode
}

func (d *Deque) Pop() int {  // -1, 2, 3, -1
    if d.IsEmpty() {
        return -1
    }
    oldTail := d.Tail.Prev // 3
    oldTail.Prev.Next = d.Tail // 2 > -1
    d.Tail.Prev = oldTail.Prev // -1 > 2
    return oldTail.Val
}

func (d *Deque) PopLeft() int {
    if d.IsEmpty() { return -1 }
    oldHead := d.Head.Next
    d.Head.Next = oldHead.Next
    oldHead.Next.Prev = d.Head
    return oldHead.Val
}
