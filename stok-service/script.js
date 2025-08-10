import http from "k6/http";
import { check } from "k6";

export const options = {
  vus: 100000,
  duration: "1s",
};

export default function () {
  // Set cookie manual via header
  const headers = {
    headers: {
      Cookie:
        "TOKEN=eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJ1c2VyX2lkIjoiODUwNzMxMDUtZTdjMC00Y2Y4LWIxNTItNjA5YjE4ODI4M2FmIiwicm9sZSI6ImFkbWluX2d1ZGFuZyIsInNlc3Npb24iOiI0ZjJmZDdhNy1mMWQwLTQwOGItYWYwMi0yMmY0NGI0NWRjNTUiLCJpc19hZG1pbiI6ZmFsc2UsImlzcyI6ImF1dGgtc2VydmljZSIsInN1YiI6Ijg1MDczMTA1LWU3YzAtNGNmOC1iMTUyLTYwOWIxODgyODNhZiIsImF1ZCI6WyJxbWFzLXNlcnZpY2UiXSwiZXhwIjoxNzU0MzQ4NTcwLCJpYXQiOjE3NTQzNDc2NzAsImp0aSI6IjRmMmZkN2E3LWYxZDAtNDA4Yi1hZjAyLTIyZjQ0YjQ1ZGM1NSJ9.CGDq8ZQPck3S4smqxEc57qG5WUQNq00PPB8F7XL0V6A;",
    },
  };

  const res = http.get(
    "https://192.168.1.53:3003/api/stok/produk/gudang-auth",
    headers
  );

  check(res, {
    "status is 200": (r) => r.status === 200,
  });
}
