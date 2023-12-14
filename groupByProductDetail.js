const fs = require('fs');

const rawData = `
[
  {
    "id": 1161607,
    "asking_price": "2100000.00",
    "box_condition": "SEMPURNA",
    "US": "5.5W",
    "size_id": 77
  },
  {
    "id": 1269872,
    "asking_price": "2300000.00",
    "box_condition": "SEMPURNA",
    "US": "5.5W",
    "size_id": 77
  },
  {
    "id": 1291163,
    "asking_price": "1250000.00",
    "box_condition": "NO_BOX",
    "US": "6W",
    "size_id": 78
  },
  {
    "id": 1309282,
    "asking_price": "1250000.00",
    "box_condition": "NO_BOX",
    "US": "6W",
    "size_id": 78
  },
  {
    "id": 1239591,
    "asking_price": "1400000.00",
    "box_condition": "SEMPURNA",
    "US": "6W",
    "size_id": 78
  }
]
`

const data = JSON.parse(rawData);

let uniquePairs = {};
let filteredData = [];

data.forEach(item => {
    let key = `${item.size_id}-${item.box_condition}`;
    if (!uniquePairs[key]) {
      uniquePairs[key] = true;
      filteredData.push(item);
    }
  });

fs.writeFile('groupBySizeAndBoxCondition.json', JSON.stringify(filteredData, null, 2), (err) => {
    if (err) throw err;
    console.log('Data written to file');
});
  