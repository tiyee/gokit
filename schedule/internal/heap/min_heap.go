package heap

import (
	"iter"
	"slices"
)

// Heap 泛型最小堆实现
type Heap[T any] struct {
	items []T
	less  func(i, j T) bool
}

// New 创建新的堆
func New[T any](less func(i, j T) bool) *Heap[T] {
	return &Heap[T]{
		items: make([]T, 0),
		less:  less,
	}
}

// Len 返回堆中元素数量
func (h *Heap[T]) Len() int {
	return len(h.items)
}

// Top 返回堆顶元素（不移除）
func (h *Heap[T]) Top() T {
	if len(h.items) == 0 {
		var zero T
		return zero
	}
	return h.items[0]
}

// Inserts 追加序列中的所有元素，然后重建堆。
func (h *Heap[T]) Inserts(seq iter.Seq[T]) {
	h.items = slices.AppendSeq(h.items, seq)
	h.Rebuild()
}

// Push 向堆中添加元素
func (h *Heap[T]) Push(item T) {
	h.items = append(h.items, item)
	h.up(len(h.items) - 1)
}

// Pop 移除并返回堆顶元素
func (h *Heap[T]) Pop() T {
	return h.Remove(0)
}

// Drain 清空堆并将原切片交给调用方，元素按堆内顺序排列。
func (h *Heap[T]) Drain() []T {
	items := h.items
	h.items = nil
	return items
}

// Remove 移除指定索引的元素
func (h *Heap[T]) Remove(index int) T {
	if index < 0 || index >= len(h.items) {
		var zero T
		return zero
	}

	item := h.items[index]
	last := len(h.items) - 1
	h.items[index] = h.items[last]
	clear(h.items[last:])
	h.items = h.items[:last]
	if index < last {
		h.fix(index)
	}
	return item
}

// RemoveIf 移除所有满足条件的元素，并重建堆。
func (h *Heap[T]) RemoveIf(match func(T) bool) {
	h.items = slices.DeleteFunc(h.items, match)
	h.Rebuild()
}

// Update 更新指定索引的元素并重新调整堆
func (h *Heap[T]) Update(index int, item T) {
	if index < 0 || index >= len(h.items) {
		return
	}

	h.items[index] = item
	h.fix(index)
}

// fix 根据父子节点恢复堆序，也支持指针元素的优先级已原地修改。
func (h *Heap[T]) fix(index int) {
	if index > 0 && h.less(h.items[index], h.items[h.parent(index)]) {
		h.up(index)
	} else {
		h.down(index)
	}
}

// up 上浮操作
func (h *Heap[T]) up(index int) {
	for index > 0 {
		parent := h.parent(index)
		if !h.less(h.items[index], h.items[parent]) {
			break
		}
		h.swap(index, parent)
		index = parent
	}
}

// down 下沉操作
func (h *Heap[T]) down(index int) {
	for {
		left := h.leftChild(index)
		right := h.rightChild(index)
		smallest := index

		if left < len(h.items) && h.less(h.items[left], h.items[smallest]) {
			smallest = left
		}

		if right < len(h.items) && h.less(h.items[right], h.items[smallest]) {
			smallest = right
		}

		if smallest == index {
			break
		}

		h.swap(index, smallest)
		index = smallest
	}
}

// parent 返回父节点索引
func (h *Heap[T]) parent(index int) int {
	return (index - 1) / 2
}

// leftChild 返回左子节点索引
func (h *Heap[T]) leftChild(index int) int {
	return 2*index + 1
}

// rightChild 返回右子节点索引
func (h *Heap[T]) rightChild(index int) int {
	return 2*index + 2
}

// swap 交换两个元素
func (h *Heap[T]) swap(i, j int) {
	h.items[i], h.items[j] = h.items[j], h.items[i]
}

// Rebuild 重新建立堆结构
// 从最后一个非叶子节点开始，依次执行下沉操作
func (h *Heap[T]) Rebuild() {
	for i := len(h.items)/2 - 1; i >= 0; i-- {
		h.down(i)
	}
}

// FindIndex 查找元素索引（线性搜索）
func (h *Heap[T]) FindIndex(predicate func(T) bool) int {
	for i, item := range h.items {
		if predicate(item) {
			return i
		}
	}
	return -1
}
