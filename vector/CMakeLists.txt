cmake_minimum_required(VERSION 3.16)
project(agent_router_vector CXX)

set(CMAKE_CXX_STANDARD 17)
set(CMAKE_CXX_STANDARD_REQUIRED ON)

find_package(faiss REQUIRED)

add_executable(vector_server vector_server.cpp)
target_link_libraries(vector_server PRIVATE faiss)
