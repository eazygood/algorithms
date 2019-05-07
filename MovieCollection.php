<?php

/**
 * Problem https://www.e-olymp.com/en/problems/4010
 * Basically it is solves problem at hackajob challenge
 *
 * Class MovieCollection
 */
class MovieCollection {

    private const MAX_SIZE = 500000;

    /**
     * @var integer
     */
    private $numOfMovies;

    /**
     * @var array
     */
    private $movies;

    /**
     * MovieCollection constructor.
     * @param $numOfMovies
     * @param $movies
     */
    public function __construct($numOfMovies, $movies)
    {
        $this->numOfMovies = $numOfMovies;
        $this->movies = $movies;
    }

    /**
     * @return array
     */
    public function getMoviePositionInStack()
    {
        $collection = [];
        $tree = [];
        $numOfMovie = $this->numOfMovies;
        $movies = $this->movies;

        for ($i = 0; $i <= $numOfMovie; $i++) {
            $collection[$i] = 0;
        }

        for ($i = 0; $i <= self::MAX_SIZE; $i++) {
            $tree[$i] = 0;
        }

        for ($i = 1; $i <= $numOfMovie; $i++) {
            $this->update($tree, $i, 1);
            $collection[$i] = $numOfMovie - $i + 1; // reverse
        }


        $count = $numOfMovie;

        $moviePosition = [];

        foreach ($movies as $movieId) {
            $count++;
            $total = 0;
            $index = $collection[$movieId];

            while ($index > 0) {
                $total += $tree[$index];
                $index -= $this->lowbit($index);
            }

            $this->update($tree, $collection[$movieId], -1);
            $collection[$movieId] = $count;
            $this->update($tree, $collection[$movieId], 1);
            $show = $numOfMovie - $total;
            $moviePosition[] = $show;
        }

        return $moviePosition;
    }

    /**
     * @param array $tree
     * @param int $index
     * @param int $value
     */
    private function update(array &$tree, int $index, int $value) {

        if ($index >= count($tree)) {
            return;
        }
        $tree[$index] += $value;
        $index += $this->lowbit($index);
        $this->update($tree, $index, $value);
    }

    /**
     * @param int $x
     * @return int
     */
    private function lowbit(int $x)
    {
        return $x & (-$x);
    }

    public function showPosition()
    {
        $position = $this->getMoviePositionInStack();

        $len  = count($position);
        foreach ($position as $index => $item) {

            if ($index < $len - 1) {
                echo $item . ',';
                continue;
            }

            echo $item;
        }
    }

}
