import sys

tokens = iter(sys.stdin.read().split())

n = int(next(tokens))
i = int(next(tokens))
A = [0] * n
A[i] = int(next(tokens))
