# Φτιάχνει τις ενσωματωμένες μελωδίες (έργα ελεύθερα δικαιωμάτων, δική μας ενορχήστρωση).
import mido, subprocess, os, sys, re
SF='/usr/share/sounds/sf2/FluidR3_GM.sf2'
N={'C':0,'D':2,'E':4,'F':5,'G':7,'A':9,'B':11}
def pitch(s):
    m=re.match(r"([A-G])(#|b)?('*|,*)$",s); p=60+N[m[1]]+(1 if m[2]=='#' else -1 if m[2]=='b' else 0)
    return p+12*m[3].count("'")-12*m[3].count(',')
def mel(t):
    o=[]
    for tok in t.split():
        if tok=='|': continue
        n,_,d=tok.partition(':'); o.append((None if n=='r' else pitch(n), float(d or 1)))
    return o
CH={'C':[0,4,7],'D':[2,6,9],'Dm':[2,5,9],'Em':[4,7,11],'F':[5,9,12],'G':[-5,-1,2],'G7':[-5,-1,5],'Am':[-3,0,4],'E':[4,8,11],'A':[-3,1,4],'D7':[2,6,12]}
# όνομα: (τίτλος, bpm, μεταφορά, μελωδία, συγχορδίες 'X:χρόνοι', όργανα ανά επανάληψη, στυλ)
A_ODE="E E F G | G F E D | C C D E | E:1.5 D:.5 D:2 | E E F G | G F E D | C C D E | D:1.5 C:.5 C:2 |"
T={
'odi':(132,2,A_ODE+" D D E C | D E:.5 F:.5 E C | D E:.5 F:.5 E D | C D G,:2 | E E F G | G F E D | C C D E | D:1.5 C:.5 C:2",
  "C:4 G:4 C:4 G:4 C:4 G:4 C:4 G:2 C:2 G:4 G:4 G:4 Am:2 G:2 C:4 G:4 C:4 G:2 C:2",[9,73,48]),
'anoixi':(100,4,"C:.5 | E:.5 E:.5 E:.5 D:.25 C:.25 G:1.5 G:.25 F:.25 | E:.5 E:.5 E:.5 D:.25 C:.25 G:1.5 G:.25 F:.25 | E:.5 F:.25 G:.25 F:.5 E:.5 D:1.5 C:.5 | E:.5 E:.5 E:.5 D:.25 C:.25 G:1.5 G:.25 F:.25 | E:.5 E:.5 E:.5 D:.25 C:.25 G:1.5 G:.25 F:.25 | E:.5 F:.25 G:.25 E:.5 D:.5 C:1.5",
  "C:.5 C:4 C:4 F:1 C:1 G:2 C:4 C:4 F:1 G:1 C:1.5",[40,73,48]),
'proino':(150,4,"G E D C D E | G E D C D:.5 E:.5 D:.5 E:.5 | G E G A E A | G E D C:3 | G E D C D E | G E D C D:.5 E:.5 D:.5 E:.5 | G E G A E A | G D E C:3",
  "C:6 C:6 C:3 Am:3 C:6 C:6 C:6 C:3 Am:3 G:3 C:3",[73,68,48]),
'jingle':(190,5,"E E E:2 | E E E:2 | E G C:1.5 D:.5 | E:4 | F F F:1.5 F:.5 | F E E E:.5 E:.5 | E D D E | D:2 G:2 | E E E:2 | E E E:2 | E G C:1.5 D:.5 | E:4 | F F F:1.5 F:.5 | F E E E:.5 E:.5 | G G F D | C:4",
  "C:4 C:4 C:4 C:4 F:4 C:4 D7:4 G:4 C:4 C:4 C:4 C:4 F:4 C:4 G:4 C:4",[9,11,61]),
'agia_nyxta':(100,0,"G:1.5 A:.5 G | E:3 | G:1.5 A:.5 G | E:3 | D':2 D' | B:3 | C':2 C' | G:3 | A:2 A | C':1.5 B:.5 A | G:1.5 A:.5 G | E:3 | A:2 A | C':1.5 B:.5 A | G:1.5 A:.5 G | E:3 | D':2 D' | F':1.5 D':.5 B | C':3 | E':3 | C' G E | G:1.5 F:.5 D | C:3",
  "C:12 G:6 C:6 F:6 C:6 F:6 C:6 G:6 C:6 C:3 G:3 C:3",[10,48]),
'elato':(110,5,"G, | C:.75 C:.25 C:1.5 D:.5 | E:.75 E:.25 E:1.5 E:.5 | D:.5 E:.5 F B, | D C r:.5 G:.5 | G:.5 E:.5 A:1.5 G:.5 | G:.5 F:.5 F:1.5 F:.5 | F:.5 D:.5 G:1.5 F:.5 | F:.5 E:.5 E G, | C:.75 C:.25 C:1.5 D:.5 | E:.75 E:.25 E:1.5 E:.5 | D:.5 E:.5 F B, | D C:2",
  "r:1 C:3 C:3 G:3 G:1 C:2 F:3 G:3 G:3 C:3 C:3 C:3 G:3 G:1 C:2",[11,73]),
'nyxterini':(132,0,"G r:.5 D:.5 G r:.5 D:.5 | G:.5 D:.5 G:.5 B:.5 D' r | C' r:.5 A:.5 C' r:.5 A:.5 | C':.5 A:.5 F#:.5 A:.5 D r | G r:.5 D:.5 G r:.5 D:.5 | G:.5 D:.5 G:.5 B:.5 D' r | C' r:.5 A:.5 C' r:.5 A:.5 | C':.5 A:.5 F#:.5 A:.5 G r",
  "G:8 D7:8 G:8 D7:6 G:2",[48,73,9]),
'feggaraki':(116,5,"C C G G | A A G:2 | F F E E | D D C:2 | G G F F | E E D:2 | G G F F | E E D:2 | C C G G | A A G:2 | F F E E | D D C:2",
  "C:4 F:2 C:2 F:2 C:2 G:2 C:2 C:2 F:2 C:2 G:2 C:2 F:2 C:2 G:2 C:4 F:2 C:2 F:2 C:2 G:2 C:2",[10,12,73]),
'cancan':(150,2,"C:2 | D:.5 F:.5 E:.5 D:.5 G G | G:.5 A:.5 E:.5 F:.5 D D | D:.5 F:.5 E:.5 D:.5 C:.5 C':.5 B:.5 A:.5 | G:.5 F:.5 E:.5 D:.5 C:2 | D:.5 F:.5 E:.5 D:.5 G G | G:.5 A:.5 E:.5 F:.5 D D | D:.5 F:.5 E:.5 D:.5 C:.5 G:.5 D:.5 E:.5 | C:2",
  "C:2 G:2 C:2 C:2 G:2 G:2 C:2 G:2 C:2 G:2 C:2 C:2 G:2 G:2 C:2 C:2",[13,72,61]),
'menoueto':(126,0,"D' G:.5 A:.5 B:.5 C':.5 | D' G G | E' C':.5 D':.5 E':.5 F#':.5 | G' G G | C' D':.5 C':.5 B:.5 A:.5 | B C':.5 B:.5 A:.5 G:.5 | F# G:.5 A:.5 B:.5 G:.5 | A:3 | D' G:.5 A:.5 B:.5 C':.5 | D' G G | E' C':.5 D':.5 E':.5 F#':.5 | G' G G | C' D':.5 C':.5 B:.5 A:.5 | B C':.5 B:.5 A:.5 G:.5 | A B:.5 A:.5 G:.5 F#:.5 | G:3",
  "G:6 C:3 G:3 Am:3 G:3 D:6 G:6 C:3 G:3 Am:3 G:3 D7:3 G:3",[6,73]),
'eliza':(150,0,"E':.5 D#':.5 | E':.5 D#':.5 E':.5 B:.5 D':.5 C':.5 | A r:.5 C:.5 E:.5 A:.5 | B r:.5 E:.5 G#:.5 B:.5 | C' r:.5 E:.5 E':.5 D#':.5 | E':.5 D#':.5 E':.5 B:.5 D':.5 C':.5 | A r:.5 C:.5 E:.5 A:.5 | B r:.5 E:.5 C':.5 B:.5 | A:2",
  "r:1 r:3 Am:3 E:3 Am:3 r:3 Am:3 E:3 Am:2",[0,10]),
'iakovos':(120,5,"C D E C | C D E C | E F G:2 | E F G:2 | G:.5 A:.5 G:.5 F:.5 E C | G:.5 A:.5 G:.5 F:.5 E C | C G, C:2 | C G, C:2",
  "C:4 C:4 C:4 C:4 C:4 C:4 G:2 C:2 G:2 C:2",[12,72,11]),
}
def write(name,bpm,tr,m,ch,ins,strum=True):
    TPB=480; mf=mido.MidiFile(ticks_per_beat=TPB); ev=[]
    ev.append((0,mido.MetaMessage('set_tempo',tempo=mido.bpm2tempo(bpm))))
    notes=mel(m); L=sum(d for _,d in notes); t0=0.0
    chords=[]
    for tok in ch.split():
        c,d=tok.split(':'); chords.append((c,float(d)))
    assert abs(sum(d for _,d in chords)-L)<1e-6,(name,L,sum(d for _,d in chords))
    for c,v,p in((0,110,64),(1,78,44),(2,80,84)): 
        ev.append((0,mido.Message('control_change',channel=c,control=7,value=v)));ev.append((0,mido.Message('control_change',channel=c,control=10,value=p)));ev.append((0,mido.Message('control_change',channel=c,control=91,value=60)))
    ev.append((0,mido.Message('program_change',channel=1,program=24))); ev.append((0,mido.Message('program_change',channel=2,program=32)))
    for i in ins:
        up=12 if i in(73,72,9,10,11,13,40) and tr+max(p for p,_ in notes if p)<84 and i not in(40,) else 0
        ev.append((int(t0*TPB),mido.Message('program_change',channel=0,program=i)))
        t=t0
        for p,d in notes:
            if p is not None:
                ev.append((int(t*TPB)+1,mido.Message('note_on',channel=0,note=p+tr+up,velocity=100))); ev.append((int((t+d*.94)*TPB),mido.Message('note_off',channel=0,note=p+tr+up)))
            t+=d
        t=t0
        for c,d in chords:
            if c!='r':
                k=0;x=0.0
                b=CH[c]
                ev.append((int(t*TPB)+1,mido.Message('note_on',channel=2,note=36+b[0]%12+tr,velocity=80))); ev.append((int((t+d*.9)*TPB),mido.Message('note_off',channel=2,note=36+b[0]%12+tr)))
                while x<d-1e-6:
                    n=48+b[(0,2,1,2)[k%4]]+tr
                    ev.append((int((t+x)*TPB)+1,mido.Message('note_on',channel=1,note=n,velocity=66))); ev.append((int((t+x+.48)*TPB),mido.Message('note_off',channel=1,note=n))); x+=.5;k+=1
            t+=d
        t0+=L+(1 if bpm<=160 else 2)
    ev.sort(key=lambda e:e[0]); tk=mido.MidiTrack(); last=0
    for a,msg in ev: tk.append(msg.copy(time=a-last)); last=a
    tk.append(mido.Message('note_off',channel=0,note=0,time=TPB*2)); mf.tracks.append(tk); mf.save(f'/tmp/{name}.mid')
def render(name):
    subprocess.run(['fluidsynth','-ni','-q','-g','0.7','-r','44100','-F',f'/tmp/{name}.wav',SF,f'/tmp/{name}.mid'],check=True,stdout=subprocess.DEVNULL)
    subprocess.run(['ffmpeg','-v','error','-y','-i',f'/tmp/{name}.wav','-af','areverse,silenceremove=start_periods=1:start_threshold=-50dB,areverse,loudnorm=I=-16:TP=-1.5','-ar','44100','-ac','2','-b:a','128k','-map_metadata','-1',f'melodies/{name}.mp3'],check=True)
for n,(bpm,tr,m,ch,ins) in T.items(): write(n,bpm,tr,m,ch,ins); render(n)
# δύο καθαρά κουδούνια
write('kampanaki',150,0,"C G C' E' G' E' C' G C':3 r C G C' E' G' E' C' G C':3 r","C:22 C:2",[14]); 
write('ding_dong',80,0,"E C D G,:2 r G, D E C:2 r E D C G,:2 r G, D E C:3","r:24",[14])
for n in('kampanaki','ding_dong'): render(n)
