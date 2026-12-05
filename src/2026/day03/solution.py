from pathlib import Path

import numpy as np

# input_path = Path("src/2026/day03/example.txt")
input_path = Path("src/2026/day03/input.txt")
raw_input = input_path.read_text().split()
n_cols, n_rows = len(raw_input[0]), len(raw_input)

forest=np.zeros((n_rows,n_cols),dtype=int)


for i,row in enumerate(raw_input):
    for j,char in enumerate(row):
        if char == "#":
            forest[i,j]=1

# show the raw input. delete laters
for elem in forest: 
    print(elem)


def count_squares_from_point(grid,start_row,start_col):
    """check if this coordinate is part of a square"""
    counter = 0
    # print("starting check at:", start_row, start_col)
    margin_to_edge=min(n_rows-start_row-1,n_cols-start_col-1)
    # print("margin_to_edge",margin_to_edge)
    
    for delta in range(margin_to_edge): 
        # print("delta:", delta)
        corner_count = 0
        # top right:
        if grid[start_row,start_col+1+delta]:
            corner_count+=1
        else:
            continue
        # bottom left
        if grid[start_row+1+delta,start_col]:
            corner_count+=1
        else: 
            continue
        # bottom right 
        # print("checking:",start_row+1+delta,start_col+1+delta)
        if grid[start_row+1+delta,start_col+1+delta]:
            corner_count+=1
        else: 
            continue
        if corner_count==3:
            counter+=1
    return counter

def count_forest(grid):
    counter = 0
    for i,row in enumerate(forest):
        for j,col in enumerate(row): 
            if forest[i,j]:
                counter += count_squares_from_point(forest,i,j)
    return counter
resu = count_forest(forest)
print("result part a:",resu)


def iterate_loop(start_row, start_col,side_len, grid):
    """from row,col iterate a square numbers of the loop"""
    loop = []
    # top row, skip last element 
    loop += grid[start_row,start_col:start_col+side_len-1].tolist()
    # right side going down, incl first elem, skipping last
    loop += grid[start_row:start_row+side_len-1,start_col+side_len-1].tolist()
    # bottom going right to left, skipping last
    loop += grid[start_row+side_len-1,start_col+side_len-1:start_col:-1].tolist()
    # going up: 
    loop += grid[start_row+side_len-1:start_row:-1,start_col].tolist()
    return loop

    

# we go through each tree, building every possible loop from that tree in the top left
# in each loop we count number of hits 


def count_on_loop(loop_list):
    side_len = len(loop_list)//4+1
    inter_tree_dist = side_len-1
    # print(f"{inter_tree_dist=}")
    counter = 0

    # no need to check the last element in the top row
    for i, elem in enumerate(loop_list[:side_len-1]):
        if elem and all(loop_list[i+j*inter_tree_dist] for j in range(1,4)):
            counter+=1
    return counter

def part_b(forest):
    total_rows = len(forest)
    total_cols = len(forest[0])
    counter =0 

    for row, tree_row in enumerate(forest): 
        for col, tree in enumerate(tree_row):
            
            margin =min(total_rows-row-1,total_cols-col-1)
            
            if margin <= 0:
                # no room to loop
                continue
            
            max_loop_side_len = margin + 1 
            # start on 2-> margin, if margin >2
            for side_len in range(2,max_loop_side_len+1):
                loop = iterate_loop(row,col,side_len,forest)
                counter+= count_on_loop(loop)
    return counter


result = part_b(forest=forest)
print("result part b:",result)