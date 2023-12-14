// complexity for worse case is O(n log n)
// Javascript code to implement
// the above approach
function pairedElements(arr, sum, n) {
  var low = 0;
  var high = n - 1;

  while (low < high) {
    if (arr[low] + arr[high] == sum) {
      console.log("The pair is : (" + arr[low] + ", " + arr[high] + ")<br>");
    }
    if (arr[low] + arr[high] > sum) {
      high--;
    } else {
      low++;
    }
  }
}

// Driver code
// var arr = [2, 3, 4, -2, 6, 8, 9, 11];
var arr = [1, 5, 7, -1, 5];
var n = arr.length;
arr.sort(function (a, b) {
  return a - b;
});
pairedElements(arr, 6, n);
