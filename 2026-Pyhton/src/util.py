import contextlib
import os
import time


def read_input(py_path):
    dayx = os.path.basename(py_path).split('.')[0]
    relative_path = os.path.join('puzzle', dayx, 'input')
    absolute_path = os.path.join(os.path.dirname(os.path.dirname(py_path)), relative_path)
    print(f'Read: {relative_path}')
    with open(absolute_path, "r", encoding="utf-8") as f:
        return f.read()


@contextlib.contextmanager
def time_it():
    t = time.perf_counter()
    yield
    print(f"Cost: {(time.perf_counter() - t) * 1000:.4f}ms")
