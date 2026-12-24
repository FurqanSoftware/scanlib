import sys

tokens = iter(sys.stdin.read().split())

long = int(next(tokens))
class_ = int(next(tokens))
func = int(next(tokens))
main = [0] * long
for lambda_ in range(long):
	main[lambda_] = int(next(tokens))
	class_ = class_ + main[lambda_]
