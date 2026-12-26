type Node struct {
    Val int
    Next *Node
}

type LinkedList struct {
    Head *Node
}

func NewLinkedList() *LinkedList {
    return &LinkedList{ Head: &Node{Val: -1} }
}

func (ll *LinkedList) Get(index int) int {
    i := 0
    cur := ll.Head.Next
    for cur != nil {
        if i == index {
            return cur.Val
        }
        cur = cur.Next
        i++
    }

    return -1
}

func (ll *LinkedList) InsertHead(val int) {
    newNode := &Node{Val: val, Next: ll.Head.Next}
    ll.Head.Next = newNode
}

func (ll *LinkedList) InsertTail(val int) {
    cur := ll.Head
    for cur.Next != nil {
        cur = cur.Next
    }
    cur.Next = &Node{Val: val}
}

func (ll *LinkedList) Remove(index int) bool {
    i := 0
    cur := ll.Head
    for cur.Next != nil {
        if i == index {
            cur.Next = cur.Next.Next
            return true
        }
        cur = cur.Next
        i++
    }

    return false
}

func (ll *LinkedList) GetValues() []int {
    vals := []int{}
    cur := ll.Head.Next
    for cur != nil {
        vals = append(vals, cur.Val)
        cur = cur.Next
    }

    return vals
}
