/**
 * @param {number[]} citations
 * @return {number}
 */
// O (nlogn)
const hIndex2 = function(citations) {
	citations.sort((a,b) => b-a);
	let count = 0;
	for (let i = 0; i < citations.length; i++) {
		if (count < citations[i]) {
			count++;
		} else {
			return count
		}
	}

	return count;
}


// O(n)
const hIndex = function(citations) {
   const n = citations.length;
   const count = new Array(n+1).fill(0);

   for (const cit of citations) {
	   if (cit >= n) {
		   count[n] +=1
	   } else {
		   count[cit] +=1;
	   }
   }

   let pos = 0;
   for (let i = 0; i <=n; i++) {
	   for (let j = 0; j < count[i]; j++) {
		   citations[pos] = i;
		   pos++;
	   }
   }

   let hIndex = 1;
   for (let i = n -1; i >= 0; i--) {
	   if (citations[i] < hIndex) {
		   return hIndex-1;
	   }

	   hIndex++;
   }

   return n;
}