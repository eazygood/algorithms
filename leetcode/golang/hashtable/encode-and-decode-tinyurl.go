package main

import (
	"fmt"
	"math/rand"
	"strings"
	"time"
)

type Codec struct {
	tinyUrl string
	letters string
	encoded map[string]string
	decoded map[string]string
}

type Encoded struct {
	key   string
	value string
}

func RandStringBytes(n int) string {
	var letters = []rune("abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789")
	var seededRand *rand.Rand = rand.New(
		rand.NewSource(time.Now().UnixNano()))

	b := make([]rune, n)
	for i := range b {
		b[i] = letters[seededRand.Intn(len(letters))]
	}

	return string(b)
}

func Constructor() *Codec {
	return &Codec{
		tinyUrl: "http://tinyurl.com/",
		letters: "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789",
		encoded: make(map[string]string),
		decoded: make(map[string]string),
	}
}

// Encodes a URL to a shortened URL.
func (this *Codec) encode(longUrl string) string {
	if code, ok := this.encoded[longUrl]; ok {
		return this.tinyUrl + code
	}

	arr := make([]string, 6)

	for i := 0; i < 6; i++ {
		arr[i] = string(this.letters[rand.Intn(len(this.letters))])
	}

	code := strings.Join(arr, "")
	this.encoded[longUrl] = code
	this.decoded[code] = longUrl

	return this.tinyUrl + code
}

// Decodes a shortened URL to its original URL.
func (this *Codec) decode(shortUrl string) string {
	str := strings.Split(shortUrl, "/")

	hash := str[len(str)-1]
	if url, ok := this.decoded[hash]; ok {
		return url
	}

	return ""
}

/**
 * Your Codec object will be instantiated and called as such:
 * obj := Constructor();
 * url := obj.encode(longUrl);
 * ans := obj.decode(url);
 */

func main() {
	longUrl := "https://leetcode.com/problems/design-tinyurl"
	obj := Constructor()
	url := obj.encode(longUrl)
	ans := obj.decode(url)
	fmt.Println(url)
	fmt.Println(ans)
}
