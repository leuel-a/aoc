<?php
$input_file = "input.txt";
$contents = rtrim(file_get_contents($input_file));

array_map(explode(",", $contents));
