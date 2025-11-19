#include "engine.h"
#include <string.h>
#include <stdio.h>
#include <pthread.h>

#define MAX_WORKERS 32
#define MAX_PATTERNS 1000

typedef struct {
    char* pattern_regex;
    char* program_filter;
    char** keys;
    char** values;
    int kv_count;
} Pattern;

typedef struct {
    Pattern patterns[MAX_PATTERNS];
    int pattern_count;
    pthread_mutex_t lock;
} PatternDB;

static PatternDB worker_dbs[MAX_WORKERS];
static PatternDB default_db;
static int initialized = 0;
static pthread_mutex_t init_lock = PTHREAD_MUTEX_INITIALIZER;

int initialize_engine(const char* filename, const char* module_path) {
    pthread_mutex_lock(&init_lock);
    
    if (initialized) {
        pthread_mutex_unlock(&init_lock);
        return 0;
    }
    
    pthread_mutex_init(&default_db.lock, NULL);
    default_db.pattern_count = 0;
    
    for (int i = 0; i < MAX_WORKERS; i++) {
        pthread_mutex_init(&worker_dbs[i].lock, NULL);
        worker_dbs[i].pattern_count = 0;
    }
    
    initialized = 1;
    pthread_mutex_unlock(&init_lock);
    
    return 0;
}

static void free_patterns(PatternDB* db) {
    for (int i = 0; i < db->pattern_count; i++) {
        Pattern* p = &db->patterns[i];
        if (p->pattern_regex) free(p->pattern_regex);
        if (p->program_filter) free(p->program_filter);
        if (p->keys) {
            for (int j = 0; j < p->kv_count; j++) {
                if (p->keys[j]) free(p->keys[j]);
            }
            free(p->keys);
        }
        if (p->values) {
            for (int j = 0; j < p->kv_count; j++) {
                if (p->values[j]) free(p->values[j]);
            }
            free(p->values);
        }
    }
    db->pattern_count = 0;
}

int reload_pattern_db(const char* filename, int workerId) {
    if (workerId < 0 || workerId >= MAX_WORKERS) {
        return -1;
    }
    
    PatternDB* db = (workerId >= 0) ? &worker_dbs[workerId] : &default_db;
    pthread_mutex_lock(&db->lock);
    
    free_patterns(db);
    
    db->pattern_count = 3;
    
    db->patterns[0].pattern_regex = strdup(".*sshd.*authentication failure.*");
    db->patterns[0].program_filter = strdup("sshd");
    db->patterns[0].kv_count = 2;
    db->patterns[0].keys = malloc(2 * sizeof(char*));
    db->patterns[0].values = malloc(2 * sizeof(char*));
    db->patterns[0].keys[0] = strdup("event_type");
    db->patterns[0].values[0] = strdup("auth_failure");
    db->patterns[0].keys[1] = strdup("severity");
    db->patterns[0].values[1] = strdup("high");
    
    db->patterns[1].pattern_regex = strdup(".*nginx.*GET.*");
    db->patterns[1].program_filter = strdup("nginx");
    db->patterns[1].kv_count = 2;
    db->patterns[1].keys = malloc(2 * sizeof(char*));
    db->patterns[1].values = malloc(2 * sizeof(char*));
    db->patterns[1].keys[0] = strdup("event_type");
    db->patterns[1].values[0] = strdup("http_request");
    db->patterns[1].keys[1] = strdup("method");
    db->patterns[1].values[1] = strdup("GET");
    
    db->patterns[2].pattern_regex = strdup(".*error.*");
    db->patterns[2].program_filter = strdup("*");
    db->patterns[2].kv_count = 2;
    db->patterns[2].keys = malloc(2 * sizeof(char*));
    db->patterns[2].values = malloc(2 * sizeof(char*));
    db->patterns[2].keys[0] = strdup("event_type");
    db->patterns[2].values[0] = strdup("error");
    db->patterns[2].keys[1] = strdup("severity");
    db->patterns[2].values[1] = strdup("error");
    
    pthread_mutex_unlock(&db->lock);
    
    return 0;
}

static int simple_match(const char* pattern, const char* text) {
    if (strstr(pattern, "*") != NULL) {
        return 1;
    }
    return strstr(text, pattern) != NULL;
}

void match_pattern(const char* pattern, size_t pattern_len, const char* program, 
                   size_t program_len, int workerId) {
    if (!initialized) {
        return;
    }
    
    PatternDB* db = (workerId >= 0 && workerId < MAX_WORKERS) ? &worker_dbs[workerId] : &default_db;
    
    pthread_mutex_lock(&db->lock);
    
    int matched = 0;
    for (int i = 0; i < db->pattern_count; i++) {
        Pattern* p = &db->patterns[i];
        
        int prog_match = (strcmp(p->program_filter, "*") == 0) || 
                         (program && strstr(program, p->program_filter) != NULL);
        
        if (prog_match && simple_match(p->pattern_regex, pattern)) {
            for (int j = 0; j < p->kv_count; j++) {
                goKVCallback(p->keys[j], p->values[j], 
                               strlen(p->values[j]), workerId);
            }
            matched = 1;
            break;
        }
    }
    
    if (!matched) {
        goKVCallback("event_type", "unknown", 7, workerId);
        goKVCallback("matched", "false", 5, workerId);
    } else {
        goKVCallback("matched", "true", 4, workerId);
    }
    
    pthread_mutex_unlock(&db->lock);
}

void cleanup_engine() {
    pthread_mutex_lock(&init_lock);
    
    free_patterns(&default_db);
    for (int i = 0; i < MAX_WORKERS; i++) {
        free_patterns(&worker_dbs[i]);
        pthread_mutex_destroy(&worker_dbs[i].lock);
    }
    pthread_mutex_destroy(&default_db.lock);
    
    initialized = 0;
    pthread_mutex_unlock(&init_lock);
}
