const findSumOfTwo = (A, val) => {
	// let i = 0;
	// let found = 0;

	// while (A.length > i) {
	// 	const num = A[i];

	// 	for (let j = i + 1; j < A.length; j++) {
	// 		if (num + A[j] === val) {
	// 			found++;
  //       return true;
	// 		}

	// 		// if (found > 1) {
	// 		// 	return true;
	// 		// }
	// 	}

	// 	i++;
	// }


	const found = new Set();

	for (let a in A) {
	  if (found.has(val - A[a])){
		return true;
	  }
  
	  found.add(A[a]);
	}
  
	return false;
}