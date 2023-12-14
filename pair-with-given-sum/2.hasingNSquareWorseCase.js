// complexity for worse case is O(c + n) where c is the count of pairs with a given sum
// JavaScript implementation of simple method to
// find count of pairs with given sum.
// Returns number of pairs in arr[0..n-1]
// with sum equal to 'sum'
function printPairs(arr, n, sum) {
  // Store counts of all elements in map m
  var m = {};

  // Traverse through all elements
  for (var i = 0; i < n; i++) {
    // Search if a pair can be formed with
    // arr[i].
    var rem = sum - arr[i];

    if (m.hasOwnProperty(rem)) {
      var count = m[rem];

      for (var j = 0; j < count; j++) {
        console.log("(" + rem + ", " + arr[i] + ")" + "<br>");
      }
    }

    if (m.hasOwnProperty(arr[i])) {
      m[arr[i]]++;
    } else {
      m[arr[i]] = 1;
    }
  }
}

// Driver code
var arr = [1, 5, 7, -1, 5];
var n = arr.length;
var sum = 6;

printPairs(arr, n, sum);

// This code is contributed by rdtank.
