cmake_minimum_required(VERSION 3.22.1)
project(tsynapse-pty CXX)

set(CMAKE_CXX_STANDARD 17)
set(CMAKE_CXX_STANDARD_REQUIRED ON)

add_library(tsynapse-pty SHARED pty.cpp)
target_compile_options(tsynapse-pty PRIVATE -Wall -Wextra -Werror -fvisibility=hidden)
