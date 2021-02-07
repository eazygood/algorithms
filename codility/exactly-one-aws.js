// const A =[3,8,2,3,3,2]
const A =[7,1,2,8,2]
// const A =[3,1,4,1,5]
// const A =[5,5,5,5,5]
// const A =[5,5,5,5,6]
// const A =[5,5,5,5,5,6,6,6,6,6,6]

function solution(A) {
	const withoutDuplicates = [...new Set(A)]
	const occuredNtimes = []
	const getIntOccurance = (nums, searchValue) => {
		return nums.filter((v) => (v === searchValue)).length;
	}

	for (let i = 0; i < withoutDuplicates.length; i++) {
		const occured = getIntOccurance(A, withoutDuplicates[i]);
		if (withoutDuplicates[i] === occured) {
			occuredNtimes.push(withoutDuplicates[i]);
		}
	}

	if (occuredNtimes.length === 0) {
		return 0
	}

	return Math.max(...occuredNtimes)
}

console.log(solution(A))