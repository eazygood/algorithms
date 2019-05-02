<?php

/**
 * Find Longest Increasing Subsequence Size (O(n^2))
 */
function findLIS(array $sequence) {
    $lis = [];
    $max =0;
    $sizeOfArray = count($sequence);

    // initialize LIS values
    for ($i = 0; $i < $sizeOfArray;$i++) {
        $lis[$i] = 1;
    }

    // compute optimized LIS values in bottom up manner
    for ($i = 1; $i < $sizeOfArray;$i++) {
        for ($j = 0; $j < $i; $j++) {
            if ($sequence[$i] > $sequence[$j] && $lis[$i] < $lis[$j] + 1) {
                $lis[$i] = $lis[$j] + 1;
            }
        }
    }

    return max($max);
}
