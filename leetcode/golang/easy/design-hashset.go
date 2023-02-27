package easy

type MyHashSet struct {
    list []int
}


func Constructor() MyHashSet {
    return MyHashSet{make([]int, 0)}
}


func (this *MyHashSet) Add(key int)  {
	if len(this.list) < 1 {
		this.list = append(this.list, key)
		return
	}

    for _, v := range this.list {
		if v == key {
			return
		}
	}

	this.list = append(this.list, key)
}


func (this *MyHashSet) Remove(key int)  {
    if len(this.list) < 1 {
		return
	}

	for i, v := range this.list {
		if v == key {
			this.list = append(this.list[:i], this.list[i+1:]... )

			return
		}
	}
}


func (this *MyHashSet) Contains(key int) bool {
	if len(this.list) < 1 {
		return false
	}

	for , v := range this.list {
		if v == key {
			return true
		}
	}

	return false
}


/**
 * Your MyHashSet object will be instantiated and called as such:
 * obj := Constructor();
 * obj.Add(key);
 * obj.Remove(key);
 * param_3 := obj.Contains(key);
 */