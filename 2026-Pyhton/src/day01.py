import util

EXAMPLE = """57
57
55
57
76
78
57
45
43
78
43
76
43
78
57
45
57
76
43
43
76"""


class Context:
    raw_data: str
    nums: list[int]


def parse():
    ctx = Context()
    # ctx.raw_data = EXAMPLE
    ctx.raw_data = util.read_input(__file__)
    ctx.nums = [int(line) for line in ctx.raw_data.splitlines()]
    return ctx


def solve1(ctx: Context) -> int:
    count = {}
    for n in ctx.nums:
        count.setdefault(n, 0)
        count[n] += 1

    count2 = list(count.items())
    count2 = sorted(count2, key=lambda item: item[1], reverse=True)

    ans = 1
    for v in count2[:3]:
        ans *= v[0]
    return ans


def solve2(ctx: Context) -> int:
    count = {}
    for n in ctx.nums:
        count.setdefault(n, 0)
        count[n] += 1

    count2 = list(count.items())
    count2 = sorted(count2, key=lambda item: item[1])

    ans = 1
    for v in count2[:3]:
        ans *= v[0]
    return ans


if __name__ == "__main__":
    ctx = parse()
    with util.time_it():
        print(f"Solve1: {solve1(ctx)}")
        print(f"Solve2: {solve2(ctx)}")
