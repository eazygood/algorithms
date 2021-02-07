const A = [1,3,1,4,2,3,5,4];


function solution(X, A) {
	const withoutDuplicate = [...new Set(A)]

	const test = withoutDuplicate.length != X ? -1 : A.indexOf(withoutDuplicate[withoutDuplicate.length - 1]);
	console.log(test);
}


solution(5,A)