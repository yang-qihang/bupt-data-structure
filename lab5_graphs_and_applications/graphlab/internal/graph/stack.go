package graph

// one frame of the stack representing the current state of one particular node
type dfsFrame struct {
	vertex int
	next   *adjNode
}

// one node of the stack = one frame of the stack + the link to the next node
type stackNode struct {
	frame dfsFrame
	next  *stackNode
}

// We use the head of the linked list to represent the top of the stack
// since it's quite convinient
type frameStack struct {
	top *stackNode
}

func (s *frameStack) push(frame dfsFrame) {
	s.top = &stackNode{
		frame: frame,
		next:  s.top,
	}
}

func (s *frameStack) pop() (dfsFrame, bool) {
	if !s.isEmpty() {
		tmp_top := s.top
		s.top = s.top.next
		return tmp_top.frame, true
	}

	return dfsFrame{}, false
}

func (s *frameStack) peek() (*dfsFrame, bool) {
	if !s.isEmpty() {
		return &s.top.frame, true
	}
	return nil, false
}

func (s *frameStack) isEmpty() bool {
	if s.top == nil {
		return true
	} else {
		return false
	}
}
