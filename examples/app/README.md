# application example

An app directory. `app.boq` names the unit `application-example` and writes `import("math")`. The build is given [`../libs/math`](../libs/math) with `-l`.

From the repository root:

```sh
go run ./cmd/boqc -l examples/libs/math examples/app
```

That writes `examples/app/build/math.boqc` and `examples/app/build/application-example.boqc`. A later build reuses `math.boqc` until the library sources change, then links the library back into the app.
