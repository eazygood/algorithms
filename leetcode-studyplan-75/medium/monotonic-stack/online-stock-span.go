package monotonicstack

type StockSpanner struct {
	stocks     []DayStock
	currentDay int
}

type DayStock struct {
	price int
	day   int
}

func Constructor() StockSpanner {
	return StockSpanner{
		stocks:     make([]DayStock, 0),
		currentDay: 0,
	}
}

func (this *StockSpanner) Next(price int) int {
	span := 1
	this.currentDay += 1

	for len(this.stocks) != 0 && price >= this.stocks[len(this.stocks)-1].price {
		this.stocks = this.stocks[:len(this.stocks)-1]
	}

	if len(this.stocks) != 0 {
		span = this.currentDay - this.stocks[len(this.stocks)-1].day
	} else {
		span = this.currentDay
	}

	this.stocks = append(this.stocks, DayStock{
		price: price,
		day:   this.currentDay,
	})

	return span
}

/**
 * Your StockSpanner object will be instantiated and called as such:
 * obj := Constructor();
 * param_1 := obj.Next(price);
 */
