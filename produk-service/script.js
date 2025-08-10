import http from "k6/http";
import { sleep, check } from "k6";

export const options = {
  vus: 10000,
  duration: "1s",
};

export default function () {
  let res = http.get("https://192.168.1.53:3002/api/produk");
  check(res, { "status is 200": (res) => res.status === 200 });
  // sleep(1);
}
