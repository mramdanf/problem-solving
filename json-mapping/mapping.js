const fs = require('fs');
// read json from data.json file
const rawData = fs.readFileSync('data.json');

const data = JSON.parse(rawData);
const list = data.data.data;
const mappedData = list.map(item => {
  const { user_sell_currency, price, price_with_currency, display_name, latest_price: { id: user_sell_id } } = item;
  return {
    user_sell_id,
    user_sell_currency,
    price,
    price_with_currency,
    display_name,
  }
});

fs.writeFile('mapping.json', JSON.stringify(mappedData, null, 2), (err) => {
  if (err) throw err;
  console.log('Data written to file');
});