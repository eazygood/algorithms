
var ATM = function() {
    this.bankNotes = new Array(5).fill(0);
    this.bankNotesValue = [20,50,100,200,500]
};

/** 
 * @param {number[]} banknotesCount
 * @return {void}
 */
ATM.prototype.deposit = function(banknotesCount) {
    for (let i = 0; i < 5; i++) {
        this.bankNotes[i] += banknotesCount[i];
    }

    return this.bankNotes
};

/** 
 * @param {number} amount
 * @return {number[]}
 */
ATM.prototype.withdraw = function(amount) {
    let remain = amount;
    let usedBankNotes = new Array(5).fill(0);
    // let withdraw = new Array(5).fill(0);
    let tmp = [...this.bankNotes];
    for (let i = 4; i >=0; i--) {
        if (tmp[i] > 0 && remain >= this.bankNotesValue[i]) {
            const bankNote = Math.floor(remain/ this.bankNotesValue[i])
            const maxCanUse = Math.min(bankNote, tmp[i]);
            usedBankNotes[i] = maxCanUse;
            tmp[i] -= maxCanUse;
            remain -= maxCanUse * this.bankNotesValue[i];
        }
    }

    if (remain > 0) {
        return [-1]
    }

    this.bankNotes = tmp

    return usedBankNotes;
    // for (let i = 4; i >=0; i--) {
    //     // if (tmp[i] > 0 && remain >= this.bankNotesValue[i])
    //     const bankNote = Math.floor(amount / this.bankNotesValue[i]);
    //     withdraw[i] = Math.min(this.bankNotes[i], bankNote)
    //     amount -= withdraw[i] * this.bankNotesValue[i];
    // }

    // if (amount > 0) {
    //     return [-1];
    // }

    // for (let i = 0; i < 5; i++) {
    //     this.bankNotes[i] -= withdraw[i] 
    // }

    // return withdraw
};

/**
 * Your ATM object will be instantiated and called as such:
 * obj := Constructor();
 * obj.Deposit(banknotesCount);
 * param_2 := obj.Withdraw(amount);
 */