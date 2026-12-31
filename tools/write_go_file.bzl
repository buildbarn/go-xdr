load("@bazel_lib//lib:write_source_files.bzl", "write_source_file")

def write_go_file(name, src, out):
    """Format a generated Go source file, and check it in.

    Running the resulting target updates the copy that is checked in. A
    test named "${name}_test" is created to ensure it is up to date.
    """
    native.genrule(
        name = name + "_formatted",
        srcs = [src],
        outs = [name + "_formatted/" + out],
        cmd = "$(execpath @cc_mvdan_gofumpt//:gofumpt) -s -extra $< > $@",
        tools = ["@cc_mvdan_gofumpt//:gofumpt"],
    )

    write_source_file(
        name = name,
        in_file = name + "_formatted",
        out_file = out,
        visibility = ["//:__pkg__"],
    )
