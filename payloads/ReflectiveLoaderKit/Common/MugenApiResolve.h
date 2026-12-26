#ifndef MUGEN_API_RESOLVE_H
#define MUGEN_API_RESOLVE_H

#include <windows.h>

#define MUGEN_HASH_KEY 5381

DWORD   MugenHashString( PVOID String, SIZE_T LengthBytes );
PVOID   MugenModuleByHash( DWORD ModuleHash );
PVOID   MugenExportByHash( PVOID ModuleBase, DWORD ExportHash );

#endif