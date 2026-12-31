package "github.com/buildbarn/go-xdr/pkg/compiler/tests/floating_point";

struct sample {
  float single;
  double precise;
  double history<3>;
  float coordinates[2];
};
