import util

# 'roygbv'
EXAMPLE = """roygbvroygbvroygbv"""


M = {
    'r': 0,
    'o': 1,
    'y': 2,
    'g': 3,
    'b': 4,
    'v': 5,
}


class Context:
    raw_data: str


def parse():
    ctx = Context()
    # ctx.raw_data = EXAMPLE
    ctx.raw_data = util.read_input(__file__).strip()
    return ctx


def solve1(ctx: Context) -> int:
    ans = 0
    index = 0
    for c in ctx.raw_data:
        c2 = M[c]
        if c2 > index:
            ans += c2 - index
        else:
            ans += c2 + 6 - index
        index = c2
    return ans


def solve2(ctx: Context) -> int:
    count = {}
    for c in ctx.raw_data:
        count.setdefault(c, 0)
        count[c] += 1

    ans = 0
    index = 0
    while count:
        max_step = 0
        max_target = '0'
        for i, c in count.items():
            c2 = M[i]
            if c2 > index:
                step = c2 - index
            else:
                step = c2 + 6 - index
            if step > max_step:
                max_step = step
                max_target = i
        ans += max_step
        index = M[max_target]
        count[max_target] -= 1
        if count[max_target] <= 0:
            count.pop(max_target)
    return ans


if __name__ == "__main__":
    ctx = parse()
    with util.time_it():
        print(f"Solve1: {solve1(ctx)}")
        print(f"Solve2: {solve2(ctx)}")
