const http = require('http');
const port = process.argv || 8081;

http.createServer((req, res) => {
  res.writeHead(200, { 'Content-Type': 'application/json' });
  res.end(JSON.stringify({ serverPort: port, status: 'OK', path: req.url }));
}).listen(port, () => console.log(`Dummy server running on port ${port}`));
