import sys

tokens = iter(sys.stdin.read().split())

a = 0
b = 0
n = 0
while True:
	try:
		a = int(next(tokens))
		b = int(next(tokens))
	except StopIteration:
		break
	n = n + 1
