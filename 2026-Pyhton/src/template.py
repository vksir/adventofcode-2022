import util

EXAMPLE = """"""


class Context:
    raw_data: str


def parse():
    ctx = Context()
    # ctx.raw_data = EXAMPLE
    ctx.raw_data = util.read_input(__file__)
    return ctx


def solve1(ctx: Context) -> int:
    return 0


def solve2(ctx: Context) -> int:
    return 0


if __name__ == "__main__":
    ctx = parse()
    with util.time_it():
        print(f"Solve1: {solve1(ctx)}")
        print(f"Solve2: {solve2(ctx)}")
