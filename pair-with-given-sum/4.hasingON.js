function GFG(arr, sum) {
	// Create a Set to store unique values
	const set = new Set();
	// Iterate through the array
	for (let i = 0; i < arr.length; i++) {
		// Calculate the complement value to 
		// achieve the desired sum
		const temp = sum - arr[i];
		// Check if the complement value exists in the Set
		if (set.has(temp)) {
			console.log(`(${temp}, ${arr[i]})`);
		}
		// Add the current element to the Set
		set.add(arr[i]);
	}
}
// Main function
function main() {
	// Input array
	const arr = [1, 5, 7, -1, 5];
	// Target sum
	const sum = 6;
	// Call the function to find and print pairs
	GFG(arr, sum);
}
main();
