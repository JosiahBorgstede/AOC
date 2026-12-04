f = open("Inputs/input1.txt", "r")

counts = {}
for line in f:
	if not counts.get(line.strip()):
		counts[line.strip()] = 1
	else:
		counts[line.strip()] +=1

sorted_count = dict(sorted(counts.items(), key=lambda item: item[1]))
print(sorted_count)