package "github.com/buildbarn/go-xdr/pkg/compiler/tests/optional";

import "pkg/compiler/tests/rfc4506/rfc4506.x";

/* Optional data that is not used to construct a linked list. */

typedef int *optional_int;

struct tree {
  string label<>;
  tree *left;
  tree *right;
  int weight;
};

typedef tree *optional_tree;

struct holder {
  file *contents;
  optional_int first;
  optional_int second;
  optional_tree root;
};

/* Linked list whose elements only have fields of a fixed size, and that
   refers to itself through a type definition. */

typedef number *numbers;

struct number {
  int value;
  numbers next;
};

/* Types declared by another file. */

struct foreign {
  stringlist1 a;
  stringlist3 b;
  stringentry1 c;
  eggbox d;
  numbers e<2>;
};
