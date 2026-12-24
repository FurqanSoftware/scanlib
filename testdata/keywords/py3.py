_ = None
long, class, func = map(int, input().split())
main = [0] * long
for lambda in range(0, long):
	if _ == None: _ = input().split()
	main[lambda] = int(_.pop(0))
	class = class+main[lambda]
_ = None
