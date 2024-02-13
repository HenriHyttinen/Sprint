# find the total number of files and directories in the current directory and sub-directories
total_items=$(find . -type f -o -type d | wc -l)

# Multiply the count by 5
result=$((total_items *5))

#Print the result with the specified formatting
printf "\t\vTotal files * 5: $result\v\n"