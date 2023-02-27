class NaivePQ {

    constructor(comparator = (a, b) => b - a) {
        this.array = [];
        this.comparator = comparator
        this.top = 0;
    }
    
    add(val) {
        this.array.push(val);
        this.array.sort(this.comparator);
        
        this.size = this.array.length;
    }
    
    remove() {
        if (!this.size) {
            return null
        }
        
        const value = this.array.shift();
        
        return value;
    }
    
    peek() {
        return this.array[this.top];
    }
}

class Heap {
  constructor(comparator = (a, b) => a - b) {
    this.array = [];
    this.comparator = (i1, i2) => {
      const value = comparator(this.array[i1], this.array[i2]);
      if (Number.isNaN(value)) { throw new Error(`Comparator should evaluate to a number. Got ${value} when comparing ${this.array[i1]} with ${this.array[i2]}`); }
      return value;
    };
  }

  /**
   * Insert element
   * @runtime O(log n)
   * @param {any} value
   */
  add(value) {
    this.array.push(value);
    this.bubbleUp();
  }

  /**
   * Retrieves, but does not remove, the head of this heap
   * @runtime O(1)
   */
  peek() {
    return this.array[0];
  }

  /**
   * Retrieves and removes the head of this heap, or returns null if this heap is empty.
   * @runtime O(log n)
   */
  remove(index = 0) {
    if (!this.size) return null;
    this.swap(index, this.size - 1); // swap with last
    const value = this.array.pop(); // remove element
    this.bubbleDown(index);
    return value;
  }

  /**
   * Returns the number of elements in this collection.
   * @runtime O(1)
   */
  get size() {
    return this.array.length;
  }

  /**
   * Move new element upwards on the heap, if it's out of order
   * @runtime O(log n)
   */
  bubbleUp() {
    let index = this.size - 1;
    const parent = (i) => Math.ceil(i / 2 - 1);
    while (parent(index) >= 0 && this.comparator(parent(index), index) > 0) {
      this.swap(parent(index), index);
      index = parent(index);
    }
  }

  /**
   * After removal, moves element downwards on the heap, if it's out of order
   * @runtime O(log n)
   */
  bubbleDown(index = 0) {
    let curr = index;
    const left = (i) => 2 * i + 1;
    const right = (i) => 2 * i + 2;
    const getTopChild = (i) => (right(i) < this.size
      && this.comparator(left(i), right(i)) > 0 ? right(i) : left(i));

    while (left(curr) < this.size && this.comparator(curr, getTopChild(curr)) > 0) {
      const next = getTopChild(curr);
      this.swap(curr, next);
      curr = next;
    }
  }

  /**
   * Swap elements on the heap
   * @runtime O(1)
   * @param {number} i1 index 1
   * @param {number} i2 index 2
   */
  swap(i1, i2) {
    [this.array[i1], this.array[i2]] = [this.array[i2], this.array[i1]];
  }
}


/**
 * @param {number[]} nums
 * @return {number}
 */
const minimumDeviation = function(nums) {
    // make all odd to even
      // 2. find min of trans nums
    
    // 3. find diff
    
    // 4 . save difff
    
    // 5 if max is even then return diff otherwise odd devide by 2
    
    // loop again form 1 to 5 steps
    // const trans = nums.map(n => n % 2 === 1 ? n * 2 : n)
    
    const pq = new Heap((a,b) => b - a);
    
    let min = Number.MAX_VALUE;
    
    for (let i = 0; i < nums.length; i++) {
        let num = nums[i]
        if (num % 2 === 1) {
            num = num * 2;
        }

        min = Math.min(min, num);
        
        pq.add(num)
    }
    
    // console.log(pq);
    
    
    let diff = Number.MAX_VALUE;
    
    while(pq.peek() % 2 === 0) {
        let max = pq.remove();
        diff = Math.min(diff, max - min)
        min = Math.min(max / 2, min);
        pq.add(max/2)
    }
    
    return Math.min(diff, pq.peek() - min);
};