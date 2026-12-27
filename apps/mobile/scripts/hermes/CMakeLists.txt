cmake_minimum_required(VERSION 3.22)
project(pages-in-hermes C CXX)

set(HERMES_ENABLE_INTL ON CACHE BOOL "")
set(HERMES_ENABLE_TEST_SUITE OFF CACHE BOOL "")
add_subdirectory(engine EXCLUDE_FROM_ALL)

add_executable(run-in-hermes host.cpp)
target_compile_features(run-in-hermes PRIVATE cxx_std_17)
target_link_libraries(run-in-hermes PRIVATE hermesvm_a jsi)
if(APPLE)
  target_link_libraries(run-in-hermes PRIVATE "-framework Foundation")
endif()
