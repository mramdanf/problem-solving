// time complexity : O(n^2)
// JavaScript implementation of simple method to
// find print pairs with given sum.

// Returns number of pairs in arr[0..n-1]
// with sum equal to 'sum'
function printPairs(arr, n, sum)
{
	// Consider all possible pairs and check
	// their sums
	for (let i = 0; i < n; i++)
		for (let j = i + 1; j < n; j++)
			if (arr[i] + arr[j] == sum)
				console.log("(" + arr[i] + ", "
					+ arr[j] + ")" + "<br>");
}

// Driver function to test the above function

	let arr = [ 1, 5, 7, -1, 5 ];
	let n = arr.length;
	let sum = 6;
	printPairs(arr, n, sum);


// This code is contributed by Surbhi Tyagi

