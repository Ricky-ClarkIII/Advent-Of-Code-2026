package util

import "fmt"

type Node struct {
	char rune
	next *Node
}

type LinkedList struct {
	head *Node
}

func (list *LinkedList) Append(char rune) {
	newNode := &Node{char: char}

	// Check if head is empty
	if list.head == nil {
		list.head = newNode
		return
	}

	currNode := list.head
	for currNode.next != nil {
		currNode = currNode.next
	}

	currNode.next = newNode
}

func (list *LinkedList) Loop() {
	// Grab the first node and set
	firstNode := list.head
	currNode := firstNode

	if firstNode == nil {
		return
	}

	for currNode.next != nil {
		currNode = currNode.next
	}
	currNode.next = firstNode
}

func (list *LinkedList) GetHead() *Node {
	return list.head
}

func (node *Node) GetNext() *Node {
	return node.next
}

func (node *Node) GetChar() rune {
	return node.char
}

func (list *LinkedList) Print() {
	currNode := list.head

	for currNode != nil {
		fmt.Println(string(currNode.char))
		currNode = currNode.next
	}
}
