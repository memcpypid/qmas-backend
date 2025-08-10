import http from "k6/http";
import { sleep, check } from "k6";

export const options = {
  vus: 1000,
  duration: "10s",
};

export default function () {
  let res = http.get("https://192.168.1.53:3004/api/berita-content");
  check(res, { "status is 200": (res) => res.status === 200 });
  sleep(1);
}
