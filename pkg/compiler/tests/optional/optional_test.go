package optional_test

import (
	"testing"

	"github.com/buildbarn/go-xdr/pkg/compiler/tests/optional"
	"github.com/buildbarn/go-xdr/pkg/compiler/tests/rfc4506"
	"github.com/buildbarn/go-xdr/pkg/wire"
	"github.com/stretchr/testify/require"
)

func requireNumbers(t *testing.T, expected []int32, list optional.Numbers) {
	t.Helper()
	var actual []int32
	for element, ok := list.Next(); ok; element, ok = list.Next() {
		actual = append(actual, element.Value)
	}
	require.Equal(t, expected, actual)
}

func TestHolder(t *testing.T) {
	expected := []byte{
		0x00, 0x00, 0x00, 0x01, // contents is set
		0x00, 0x00, 0x00, 0x01, 'f', 0x00, 0x00, 0x00, // contents->filename
		0x00, 0x00, 0x00, 0x00, // contents->type = TEXT
		0x00, 0x00, 0x00, 0x02, 'm', 'e', 0x00, 0x00, // contents->owner
		0x00, 0x00, 0x00, 0x03, 0x01, 0x02, 0x03, 0x00, // contents->data
		0x00, 0x00, 0x00, 0x00, // first is not set
		0x00, 0x00, 0x00, 0x01, // second is set
		0xff, 0xff, 0xff, 0xf9, // *second = -7
		0x00, 0x00, 0x00, 0x01, // root is set
		0x00, 0x00, 0x00, 0x04, 'r', 'o', 'o', 't', // root->label
		0x00, 0x00, 0x00, 0x01, // root->left is set
		0x00, 0x00, 0x00, 0x04, 'l', 'e', 'a', 'f', // root->left->label
		0x00, 0x00, 0x00, 0x00, // root->left->left is not set
		0x00, 0x00, 0x00, 0x00, // root->left->right is not set
		0x00, 0x00, 0x00, 0x05, // root->left->weight = 5
		0x00, 0x00, 0x00, 0x00, // root->right is not set
		0x00, 0x00, 0x00, 0x09, // root->weight = 9
	}

	t.Run("Encode", func(t *testing.T) {
		e := wire.NewEncoder(nil)
		holder := optional.NewHolderWriter(e)
		file := holder.Contents().Set()
		file.Filename([]byte("f"))
		afterFilename := file.AfterFilename()
		afterFilename.Type().TEXT()
		afterType := afterFilename.AfterType()
		afterType.Owner([]byte("me"))
		afterType.AfterOwner().Data([]byte{1, 2, 3})
		afterContents := holder.AfterContents()
		afterContents.First().Unset()
		afterFirst := afterContents.AfterFirst()
		afterFirst.Second().Set(-7)

		root := afterFirst.AfterSecond().Root().Set()
		root.Label([]byte("root"))
		rootAfterLabel := root.AfterLabel()
		left := rootAfterLabel.Left().Set()
		left.Label([]byte("leaf"))
		leftAfterLabel := left.AfterLabel()
		leftAfterLabel.Left().Unset()
		leftAfterLeft := leftAfterLabel.AfterLeft()
		leftAfterLeft.Right().Unset()
		leftAfterLeft.AfterRight().SetWeight(5)
		rootAfterLeft := rootAfterLabel.AfterLeft()
		rootAfterLeft.Right().Unset()
		rootAfterLeft.AfterRight().SetWeight(9)
		require.Equal(t, expected, e.Bytes())
	})

	t.Run("Decode", func(t *testing.T) {
		d := wire.NewDecoder(expected)
		holder := optional.DecodeHolder(&d)
		require.NoError(t, d.Finish())

		file, ok := holder.Contents.Get()
		require.True(t, ok)
		require.Equal(t, "f", string(file.Filename))
		require.Equal(t, rfc4506.TEXT, file.Type.GetKind())
		require.Equal(t, "me", string(file.Owner))
		require.Equal(t, []byte{1, 2, 3}, file.Data)

		_, ok = holder.First.Get()
		require.False(t, ok)
		second, ok := holder.Second.Get()
		require.True(t, ok)
		require.Equal(t, int32(-7), second)

		root, ok := holder.Root.Get()
		require.True(t, ok)
		require.Equal(t, "root", string(root.Label))
		require.Equal(t, int32(9), root.Weight)
		_, ok = root.Right.Get()
		require.False(t, ok)
		left, ok := root.Left.Get()
		require.True(t, ok)
		require.Equal(t, "leaf", string(left.Label))
		require.Equal(t, int32(5), left.Weight)
		_, ok = left.Left.Get()
		require.False(t, ok)
		_, ok = left.Right.Get()
		require.False(t, ok)
	})

	t.Run("DecodeTruncated", func(t *testing.T) {
		for n := range expected {
			d := wire.NewDecoder(expected[:n])
			optional.DecodeHolder(&d)
			require.Error(t, d.Err())
		}
	})
}

func TestNumbers(t *testing.T) {
	t.Run("Empty", func(t *testing.T) {
		e := wire.NewEncoder(nil)
		optional.NewNumbersWriter(e).End()
		require.Equal(t, []byte{0, 0, 0, 0}, e.Bytes())

		d := wire.NewDecoder(e.Bytes())
		list := optional.DecodeNumbers(&d)
		require.NoError(t, d.Finish())
		requireNumbers(t, nil, list)
	})

	t.Run("Multiple", func(t *testing.T) {
		e := wire.NewEncoder(nil)
		w := optional.NewNumbersWriter(e)
		w.Add().SetValue(3)
		// Elements can be removed by rewinding the list.
		mark := w.Mark()
		w.Add().SetValue(100)
		w.Add().SetValue(101)
		w.Rewind(mark)
		w.Add().WriteValue(optional.NumberElement{Value: -4})
		w.End()
		require.Equal(t, []byte{
			0x00, 0x00, 0x00, 0x01, 0x00, 0x00, 0x00, 0x03,
			0x00, 0x00, 0x00, 0x01, 0xff, 0xff, 0xff, 0xfc,
			0x00, 0x00, 0x00, 0x00,
		}, e.Bytes())

		d := wire.NewDecoder(e.Bytes())
		list := optional.DecodeNumbers(&d)
		require.NoError(t, d.Finish())
		requireNumbers(t, []int32{3, -4}, list)
	})

	t.Run("Malformed", func(t *testing.T) {
		for name, data := range map[string][]byte{
			"MissingEnd":     {0, 0, 0, 1, 0, 0, 0, 3},
			"MissingValue":   {0, 0, 0, 1},
			"InvalidBoolean": {0, 0, 0, 1, 0, 0, 0, 3, 0, 0, 0, 2},
		} {
			t.Run(name, func(t *testing.T) {
				d := wire.NewDecoder(data)
				optional.DecodeNumbers(&d)
				require.Error(t, d.Err())
			})
		}
	})
}

func TestNumber(t *testing.T) {
	// When not accessed through a list, a structure should also
	// contain the elements that follow it.
	e := wire.NewEncoder(nil)
	w := optional.NewNumberWriter(e)
	w.SetValue(1)
	next := w.Next()
	next.Add().SetValue(2)
	next.End()
	require.Equal(t, []byte{
		0x00, 0x00, 0x00, 0x01,
		0x00, 0x00, 0x00, 0x01, 0x00, 0x00, 0x00, 0x02,
		0x00, 0x00, 0x00, 0x00,
	}, e.Bytes())

	d := wire.NewDecoder(e.Bytes())
	number := optional.DecodeNumber(&d)
	require.NoError(t, d.Finish())
	require.Equal(t, int32(1), number.Value)
	requireNumbers(t, []int32{2}, number.Next)
}

func TestOptionalOverwrite(t *testing.T) {
	// Writing an optional value repeatedly should cause the last one
	// to be used.
	e := wire.NewEncoder(nil)
	w := optional.NewOptionalTreeWriter(e)
	w.Set().Label([]byte("some other label"))
	tree := w.Set()
	tree.Label([]byte("x"))
	afterLabel := tree.AfterLabel()
	afterLabel.Left().Set().Label([]byte("removed"))
	afterLabel.Left().Unset()
	afterLeft := afterLabel.AfterLeft()
	afterLeft.Right().Set().Label([]byte("removed"))
	afterLeft.Right().Unset()
	afterLeft.AfterRight().SetWeight(1)
	require.Equal(t, []byte{
		0x00, 0x00, 0x00, 0x01,
		0x00, 0x00, 0x00, 0x01, 'x', 0x00, 0x00, 0x00,
		0x00, 0x00, 0x00, 0x00,
		0x00, 0x00, 0x00, 0x00,
		0x00, 0x00, 0x00, 0x01,
	}, e.Bytes())

	w.Unset()
	require.Equal(t, []byte{0, 0, 0, 0}, e.Bytes())
}

func TestArrayCopying(t *testing.T) {
	// Obtain an array through the writer that created it, and append
	// its elements to another array.
	e1 := wire.NewEncoder(nil)
	source := optional.NewForeignWriter(e1)
	source.A().End()
	afterA := source.AfterA()
	afterA.B()
	afterB := afterA.AfterB()
	c := afterB.C()
	c.Item(nil)
	c.AfterItem().Next().End()
	lists := afterB.AfterC().E()
	list := lists.Add()
	list.Add().SetValue(7)
	list.End()
	elements := lists.Elements()
	require.Equal(t, 1, elements.Len())

	// Doing this twice should yield an array of two elements.
	e2 := wire.NewEncoder(nil)
	destination := optional.NewForeignWriter(e2)
	destination.A().End()
	afterA = destination.AfterA()
	afterA.B()
	afterB = afterA.AfterB()
	c = afterB.C()
	c.Item(nil)
	c.AfterItem().Next().End()
	lists = afterB.AfterC().E()
	lists.AddAll(elements)
	lists.AddAll(elements)

	d := wire.NewDecoder(e2.Bytes())
	foreign := optional.DecodeForeign(&d)
	require.NoError(t, d.Finish())
	require.Equal(t, 2, foreign.E.Len())
	for range 2 {
		list, ok := foreign.E.Next()
		require.True(t, ok)
		requireNumbers(t, []int32{7}, list)
	}
}

func TestForeign(t *testing.T) {
	// Fields whose types are declared by another file.
	eggs := rfc4506.Eggbox{1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12}
	expected := []byte{
		// a: linked list with one element.
		0x00, 0x00, 0x00, 0x01,
		0x00, 0x00, 0x00, 0x01, 'a', 0x00, 0x00, 0x00,
		0x00, 0x00, 0x00, 0x00,
		// b: array with one element, containing an empty array.
		0x00, 0x00, 0x00, 0x01,
		0x00, 0x00, 0x00, 0x01, 'b', 0x00, 0x00, 0x00,
		0x00, 0x00, 0x00, 0x00,
		// c: structure without any successors.
		0x00, 0x00, 0x00, 0x01, 'c', 0x00, 0x00, 0x00,
		0x00, 0x00, 0x00, 0x00,
		// d: a dozen eggs.
		0, 0, 0, 1, 0, 0, 0, 2, 0, 0, 0, 3, 0, 0, 0, 4,
		0, 0, 0, 5, 0, 0, 0, 6, 0, 0, 0, 7, 0, 0, 0, 8,
		0, 0, 0, 9, 0, 0, 0, 10, 0, 0, 0, 11, 0, 0, 0, 12,
		// e: array of two linked lists, the first being empty.
		0x00, 0x00, 0x00, 0x02,
		0x00, 0x00, 0x00, 0x00,
		0x00, 0x00, 0x00, 0x01, 0x00, 0x00, 0x00, 0x2a,
		0x00, 0x00, 0x00, 0x00,
	}

	t.Run("Encode", func(t *testing.T) {
		e := wire.NewEncoder(nil)
		foreign := optional.NewForeignWriter(e)
		a := foreign.A()
		a.Add().Item([]byte("a"))
		a.End()
		afterA := foreign.AfterA()
		b := afterA.B().Add()
		b.Item([]byte("b"))
		b.AfterItem().Next()
		afterB := afterA.AfterB()
		c := afterB.C()
		c.Item([]byte("c"))
		c.AfterItem().Next().End()
		afterC := afterB.AfterC()
		afterC.SetD(eggs)
		lists := afterC.E()
		lists.Add().End()
		list := lists.Add()
		list.Add().SetValue(42)
		list.End()
		require.Equal(t, expected, e.Bytes())
	})

	t.Run("Decode", func(t *testing.T) {
		d := wire.NewDecoder(expected)
		foreign := optional.DecodeForeign(&d)
		require.NoError(t, d.Finish())

		a, ok := foreign.A.Next()
		require.True(t, ok)
		require.Equal(t, "a", string(a.Item))
		_, ok = foreign.A.Next()
		require.False(t, ok)

		require.Equal(t, 1, foreign.B.Len())
		b, ok := foreign.B.Next()
		require.True(t, ok)
		require.Equal(t, "b", string(b.Item))
		require.Equal(t, 0, b.Next.Len())
		_, ok = foreign.B.Next()
		require.False(t, ok)

		require.Equal(t, "c", string(foreign.C.Item))
		_, ok = foreign.C.Next.Next()
		require.False(t, ok)

		require.Equal(t, eggs, foreign.D)

		require.Equal(t, 2, foreign.E.Len())
		list, ok := foreign.E.Next()
		require.True(t, ok)
		requireNumbers(t, nil, list)
		list, ok = foreign.E.Next()
		require.True(t, ok)
		requireNumbers(t, []int32{42}, list)
		_, ok = foreign.E.Next()
		require.False(t, ok)
	})

	t.Run("DecodeTruncated", func(t *testing.T) {
		for n := range expected {
			d := wire.NewDecoder(expected[:n])
			optional.DecodeForeign(&d)
			require.Error(t, d.Err())
		}
	})
}
