const findMissingNumber =  (input) => {
	const sum1 = input.reduce((acc, cum) => acc + cum, 0);

	// this implementation suitable as well
	// const sum2 = Array.from(Array(input.length+2).keys()).reduce((acc, cur) => acc + cur, 0)
	// return sum2 - sum1;

	let n = input.length + 1;
	const sumOfN = Math.floor((n * (n + 1)) / 2 )

	return sumOfN - sum1;
}


console.log(findMissingNumber([3,7,1,2,8,4,5]))