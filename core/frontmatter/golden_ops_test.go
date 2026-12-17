package frontmatter

import (
	"fmt"
	"math"
)

func math_Inf() float64 { return math.Inf(1) }

func applyGoldenOp(d *Doc, op goldenOp) error {
	switch op.Op {
	case "set":
		if op.Plain != nil {
			return d.Set(op.Key, Plain(*op.Plain))
		}
		// JSON numbers arrive as float64; whole ones are meant as integers.
		if f, ok := op.Value.(float64); ok && f == math.Trunc(f) {
			return d.Set(op.Key, int64(f))
		}
		return d.Set(op.Key, op.Value)
	case "delete":
		return d.Delete(op.Key)
	case "body":
		d.SetBody([]byte(op.Value.(string)))
		return nil
	}
	return fmt.Errorf("unknown op %q", op.Op)
}
