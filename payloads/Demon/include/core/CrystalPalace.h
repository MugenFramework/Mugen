#ifndef DEMON_CRYSTAL_PALACE_H
#define DEMON_CRYSTAL_PALACE_H

#ifdef DEMON_CRYSTAL_PALACE_COMPAT

VOID DemonResolveKernel32CrystalPalace( VOID );

BOOL RtAdvapi32CrystalPalace( VOID );
BOOL RtMscoreeCrystalPalace( VOID );
BOOL RtOleaut32CrystalPalace( VOID );
BOOL RtWs2_32CrystalPalace( VOID );
BOOL RtAmsiCrystalPalace( VOID );
#ifdef TRANSPORT_HTTP
BOOL RtWinHttpCrystalPalace( VOID );
#endif

#endif

#endif