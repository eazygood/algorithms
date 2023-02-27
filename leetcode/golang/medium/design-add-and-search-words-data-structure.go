package medium

type WordDictionary struct {
    root *WordDictionary
    isEnd bool
}


func Constructor() (w WordDictionary) {
    this := WordDictionary{}
    
    return this
}


func (this *WordDictionary) AddWord(word string)  {
    
}


func (this *WordDictionary) Search(word string) bool {
    return false
}


/**
 * Your WordDictionary object will be instantiated and called as such:
 * obj := Constructor();
 * obj.AddWord(word);
 * param_2 := obj.Search(word);
 */