/**
 * @param {number[]} timeSeries
 * @param {number} duration
 * @return {number}
 */
 const findPoisonedDuration = function(timeSeries, duration) {
	let timeUnderAttack = 0;

	for (let i = 0; i < timeSeries.length; i++) {
		const time = timeSeries[i];
		const nextTime = timeSeries[i+1];
		const attackEndTime = time + duration;

		if (nextTime && nextTime < attackEndTime) {
			timeUnderAttack = timeUnderAttack + (nextTime - time);
		} else {
			timeUnderAttack = timeUnderAttack + duration;
		}
	}
	return timeUnderAttack;
};

const findPoisonedDuration2 = function(timeSeries, duration) {
    const n = timeSeries.length;
    
    if (n === 0) return 0;
    
    let total = 0;
    
    for (let i = 0; i < n-1; i++) {
        total += Math.min(timeSeries[i + 1] - timeSeries[i], duration);
    }
    
	return total + duration;
};

/*
input:[1,2,3,4,5,6,7,8,9]
	1	
output: 9


input:[1,2,3,4,5,6,7,8,9]
	5	
output: 13

*/
const timeSeries = [1,2,3,4,5,6,7,8,9];
const duration = 5

// const timeSeries = [1,4];
// const duration = 2
findPoisonedDuration(timeSeries, duration);
