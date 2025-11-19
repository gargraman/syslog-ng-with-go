#ifndef ENGINE_H
#define ENGINE_H

#include <stdlib.h>
#include <stdint.h>

extern void goKVCallback(char* key, char* value, size_t value_len, int data);

typedef void (*key_value_cb)(const char* key, const char* value, size_t value_len, int data);

typedef struct AccumulatedParams {
    key_value_cb callback;
    int data;
} AccumulatedParams;

int initialize_engine(const char* filename, const char* module_path);
int reload_pattern_db(const char* filename, int workerId);
void match_pattern(const char* pattern, size_t pattern_len, const char* program, 
                   size_t program_len, int workerId);
void cleanup_engine();

#endif
