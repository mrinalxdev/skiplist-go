package skiplist

import (
	"math/rand"
	"sync"
	"time"
)

const (
	maxLevel = 32
	p        = 0.5
)

type node struct {
	key     float64
	value   any
	forward []*node
}

type SkipList struct {
	header *node
	level  int
	mu     sync.RWMutex
	rng    *rand.Rand 
	rngMu  sync.Mutex 
}

func NewSkipList() *SkipList {
	return &SkipList{
		header: &node{
			forward: make([]*node, maxLevel),
		},
		level: 1,
		rng:   rand.New(rand.NewSource(time.Now().UnixNano())),
	}
}

func (sl *SkipList) randomLevel() int {
	sl.rngMu.Lock()
	defer sl.rngMu.Unlock()
	
	level := 1
	for sl.rng.Float64() < p && level < maxLevel {
		level++
	}
	return level
}

func (sl *SkipList) Insert(key float64, value any) {
	sl.mu.Lock()
	defer sl.mu.Unlock()

	update := make([]*node, maxLevel)
	current := sl.header

	for i := sl.level - 1; i >= 0; i-- {
		for current.forward[i] != nil && current.forward[i].key < key {
			current = current.forward[i]
		}
		update[i] = current
	}
	current = current.forward[0]

	if current != nil && current.key == key {
		current.value = value
		return
	}

	newLevel := sl.randomLevel()
	if newLevel > sl.level {
		for i := sl.level; i < newLevel; i++ {
			update[i] = sl.header
		}
		sl.level = newLevel
	}

	newNode := &node{
		key:     key,
		value:   value,
		forward: make([]*node, newLevel),
	}
	for i := 0; i < newLevel; i++ {
		newNode.forward[i] = update[i].forward[i]
		update[i].forward[i] = newNode
	}
}

func (sl *SkipList) Search(key float64) any {
	sl.mu.RLock()
	defer sl.mu.RUnlock()

	current := sl.header
	for i := sl.level - 1; i >= 0; i-- {
		for current.forward[i] != nil && current.forward[i].key < key {
			current = current.forward[i]
		}
	}
	current = current.forward[0]
	if current != nil && current.key == key {
		return current.value
	}
	return nil
}

func (sl *SkipList) Delete(key float64) bool {
	sl.mu.Lock()
	defer sl.mu.Unlock()

	update := make([]*node, maxLevel)
	current := sl.header
	for i := sl.level - 1; i >= 0; i-- {
		for current.forward[i] != nil && current.forward[i].key < key {
			current = current.forward[i]
		}
		update[i] = current
	}
	current = current.forward[0]

	if current == nil || current.key != key {
		return false
	}

	for i := 0; i < sl.level; i++ {
		if update[i].forward[i] != current {
			break
		}
		update[i].forward[i] = current.forward[i]
	}

	for sl.level > 1 && sl.header.forward[sl.level-1] == nil {
		sl.level--
	}
	return true
}

type RangeResult struct {
	Key   float64
	Value any
}

func (sl *SkipList) Range(start, end float64, fn func(key float64, value any)) {
	sl.mu.RLock()
	results := make([]RangeResult, 0)
	
	current := sl.header
	for i := sl.level - 1; i >= 0; i-- {
		for current.forward[i] != nil && current.forward[i].key < start {
			current = current.forward[i]
		}
	}
	current = current.forward[0]

	for current != nil && current.key <= end {
		results = append(results, RangeResult{Key: current.key, Value: current.value})
		current = current.forward[0]
	}
	sl.mu.RUnlock()
	for _, r := range results {
		fn(r.Key, r.Value)
	}
}