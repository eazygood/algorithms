package medium

// import "container/list"

// type RecentCounter struct {
//     queue *list.List
// }

//  func Constructor() RecentCounter {
//     return RecentCounter{
//         queue: list.New(),
//     }
// }

// func (this *RecentCounter) Ping(t int) int {
//     this.queue.PushBack(t)

//     for this.queue.Front().Value.(int) < t - 3000 {
//         this.queue.Remove(this.queue.Front())
//     }

//     return this.queue.Len()
// }

type RecentCounter struct {
	queue []int
}

func Constructor() RecentCounter {
	return RecentCounter{
		queue: []int{},
	}
}

func (this *RecentCounter) Ping(t int) int {
	this.queue = append(this.queue, t)
	end := t - 3000

	count := 1
	for i := len(this.queue) - 2; i >= 0; i-- {
		if this.queue[i] < end {
			break
		}

		count++
	}

	return count
}

/**
 * Your RecentCounter object will be instantiated and called as such:
 * obj := Constructor();
 * param_1 := obj.Ping(t);
 */
