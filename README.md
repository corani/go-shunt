# Go-shunt 

Shunting Yard Algorithm implementation in Go.

## Usage

```bash
$ go run . --expr="(1+2)*(-3+4)"
RPN: [1, 2, +/2, 3, -/1, 4, +/2, */2]
(1+2)*(-3+4) = 3
```

> [!NOTE]
> In the RPN output, the number after the `/` is the number of arguments the operator takes from the stack.

## References
- [Dijkstra's original description of the Shunting yard algorithm](http://www.cs.utexas.edu/~EWD/MCReps/MR35.PDF)
- [Visual explanation on YouTube](https://www.youtube.com/watch?v=unh6aK8WMwM)
