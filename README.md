# html/template vs gomponents vs templ simple bench
## Running
```
make test
```

## Results
```
goos: linux
goarch: amd64
pkg: github.com/xomiachuna/go-templating-bench
cpu: AMD Ryzen 7 5800HS with Radeon Graphics         
BenchmarkStdOne
BenchmarkStdOne-16            	  158494	      7753 ns/op	    1305 B/op	      55 allocs/op
BenchmarkGomponentsOne
BenchmarkGomponentsOne-16     	  270260	      4292 ns/op	    2754 B/op	      89 allocs/op
BenchmarkTemplOne
BenchmarkTemplOne-16          	  934401	      1264 ns/op	     288 B/op	      19 allocs/op
BenchmarkStd100
BenchmarkStd100-16            	    1581	    768156 ns/op	  120227 B/op	    5304 allocs/op
BenchmarkGomponents100
BenchmarkGomponents100-16     	    5331	    227699 ns/op	  165043 B/op	    4652 allocs/op
BenchmarkTempl100
BenchmarkTempl100-16          	    9048	    132059 ns/op	   40102 B/op	    1902 allocs/op
BenchmarkStd1000
BenchmarkStd1000-16           	     158	   7616326 ns/op	 1200953 B/op	   53749 allocs/op
BenchmarkGomponents1000
BenchmarkGomponents1000-16    	     474	   2519283 ns/op	 1710922 B/op	   46062 allocs/op
BenchmarkTempl1000
BenchmarkTempl1000-16         	     907	   1323268 ns/op	  399653 B/op	   19002 allocs/op
PASS
ok  	github.com/xomiachuna/go-templating-bench	10.802s
```