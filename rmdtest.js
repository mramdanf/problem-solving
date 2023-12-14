const fs = require("fs");

let rawdata = fs.readFileSync("productDetail.json");
const data = JSON.parse(rawdata);
const filteredData = data.data.availables
  .map((item) => ({
    id: item.id,
    asking_price: item.asking_price,
    box_condition: item.box_condition,
    US: item.size.US,
    size_id: item.size.id,
  }));
fs.writeFile('filteredProductDetail.json', JSON.stringify(filteredData, null, 2), (err) => {
  if (err) throw err;
  console.log('Data written to file');
});
