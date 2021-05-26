

const search = (arr) => {
	let left = 0;
	let right = arr.length;

	while (left <= right) {
		let mid = Math.round((left + right) / 2);

		if ((arr[mid] !== mid + 1) && (arr[mid - 1] === mid)) {
			return mid + 1;
		} 
		
		if (arr[mid] === mid + 1){
			left = mid - 1
		} else {
			left = mid + 1
		}
	}

	return -1;
}

function search2(ar)
{
    let a = 0, b = ar.length-1;
    let mid = 0;
    while ((b - a) > 1)
    {
        mid = (a + b) / 2;
        if ((ar[a] - a) !== (ar[mid] - mid))
            b = mid;
        else if ((ar[b] - b) !== (ar[mid] - mid))
            a = mid;
    }
    return (ar[a] + 1);
}


let arr = [1, 2, 3, 4, 5, 6, 8, 9];
// arr = [1, 2, 3, 4, 6, 7, 8];
arr = [1, 2, 3, 4, 5, 6, 7, 8, 10];
console.log(search(arr));
