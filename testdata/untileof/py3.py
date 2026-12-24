import sys

tokens = iter(sys.stdin.read().split())

cmd = ""
while True:
	try:
		cmd = next(tokens)
	except StopIteration:
		break
	param = 0
	if cmd == "PUSH" or cmd == "REPEAT":
		param = int(next(tokens))
	if cmd == "REPEAT":
		pass
