import { Box, Typography, Switch, IconButton, Tooltip, Slider } from '@mui/material';
import RefreshIcon from '@mui/icons-material/Refresh';
import { GlassCard } from '../common';
import { greenSwitchStyle } from '../../constants';

function PitchShiftCard({
  enabled,
  setEnabled,
  pitchRange,
  setPitchRange,
  persistentRandomEnabled,
  setPersistentRandomEnabled,
  persistentRandomSeed,
  regeneratePersistentRandomSeed,
}) {
  return (
    <GlassCard sx={{ marginBottom: '24px' }}>
      {/* Header */}
      <Box sx={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center', marginBottom: '8px' }}>
        <Typography
          variant="h6"
          sx={{
            color: 'var(--text-primary)',
            fontSize: '18px',
            fontWeight: 600,
          }}
        >
          Pitch Shift
        </Typography>
        <Switch
          checked={enabled}
          onChange={(e) => setEnabled(e.target.checked)}
          sx={greenSwitchStyle}
        />
      </Box>
      
      {/* Description */}
      <Typography
        sx={{
          color: 'var(--text-secondary)',
          fontSize: '13px',
          lineHeight: 1.5,
          marginBottom: '20px',
        }}
      >
        Adds variance to your key press sounds by shifting the pitch within the selected range. Enable persistent random to keep each key/button mapped to a consistent pitch and source for muscle memory.
      </Typography>

      <Box sx={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center', gap: '12px', marginBottom: '16px' }}>
        <Typography sx={{ color: 'var(--text-secondary)', fontSize: '13px' }}>
          Persistent random mapping
        </Typography>
        <Switch
          checked={persistentRandomEnabled}
          onChange={(e) => setPersistentRandomEnabled(e.target.checked)}
          disabled={!enabled}
          sx={greenSwitchStyle}
        />
      </Box>

      <Box
        sx={{
          display: 'flex',
          alignItems: 'center',
          gap: '8px',
          marginBottom: '20px',
          flexWrap: 'wrap',
        }}
      >
        <Box
          sx={{
            display: 'flex',
            alignItems: 'center',
            gap: '8px',
            flex: '1 1 220px',
            minWidth: 0,
            padding: '8px 10px',
            backgroundColor: 'var(--input-bg)',
            borderRadius: '10px',
            border: '1px solid var(--input-border)',
          }}
        >
          <Typography sx={{ color: 'var(--text-tertiary)', fontSize: '12px', fontWeight: 500 }}>
            Seed
          </Typography>
          <Typography
            sx={{
              color: 'var(--text-primary)',
              fontSize: '13px',
              fontFamily: 'monospace',
              marginLeft: 'auto',
              whiteSpace: 'nowrap',
              overflow: 'hidden',
              textOverflow: 'ellipsis',
            }}
          >
            {persistentRandomSeed ?? 0}
          </Typography>
        </Box>
        <Tooltip title="Regenerate seed">
          <span>
            <IconButton
              onClick={regeneratePersistentRandomSeed}
              disabled={!enabled || !persistentRandomEnabled}
              sx={{
                color: 'var(--text-secondary)',
                border: '1px solid var(--card-border)',
                borderRadius: '10px',
                width: '36px',
                height: '36px',
                '&:hover': {
                  color: 'var(--text-primary)',
                  backgroundColor: 'var(--hover-bg-light)',
                },
                '&.Mui-disabled': {
                  color: 'var(--text-muted)',
                  borderColor: 'var(--input-border)',
                },
              }}
            >
              <RefreshIcon sx={{ fontSize: '18px' }} />
            </IconButton>
          </span>
        </Tooltip>
      </Box>

      {/* Pitch Slider */}
      <Box sx={{ marginBottom: '24px', paddingTop: '16px' }}>
        <Slider
          disableSwap
          value={pitchRange}
          onChange={(e, newValue) => setPitchRange(newValue)}
          min={-12}
          max={12}
          size="small"
          step={1}
          disabled={!enabled}
          valueLabelDisplay="on"
          valueLabelFormat={(value) => value > -1 ? `+${value}st` : `${value}st`}
          marks={[
            { value: -10, label: '-10st' },
            { value: -6, label: '-6st' },
            { value: -2, label: '-2st' },
            { value: 0, label: '-' },
            { value: 2, label: '+2st' },
            { value: 6, label: '+6st' },
            { value: 10, label: '+10st' },
          ]}
          sx={{
            color: enabled ? 'var(--accent-primary)' : 'var(--input-border)',
            '& .MuiSlider-thumb': {
              backgroundColor: enabled ? 'var(--accent-primary)' : 'var(--input-border)',
              border: '2px solid var(--bg-primary)',
              width: '16px',
              height: '16px',
              '&:hover': {
                boxShadow: enabled ? '0 0 0 8px var(--accent-bg)' : 'none',
              },
              '&.Mui-active': {
                boxShadow: enabled ? '0 0 0 12px var(--accent-bg)' : 'none',
              },
            },
            '& .MuiSlider-track': {
              backgroundColor: enabled ? 'var(--accent-primary)' : 'var(--input-border)',
              border: 'none',
              height: '4px',
            },
            '& .MuiSlider-rail': {
              backgroundColor: 'var(--hover-bg-light)',
              height: '4px',
            },
            '& .MuiSlider-mark': {
              backgroundColor: 'var(--input-border)',
              width: '2px',
              height: '8px',
            },
            '& .MuiSlider-markLabel': {
              color: 'var(--text-tertiary)',
              fontSize: '11px',
              marginTop: '8px',
            },
            '& .MuiSlider-valueLabel': {
              backgroundColor: 'var(--dropdown-bg)',
              backdropFilter: 'blur(10px)',
              color: 'var(--text-primary)',
              fontSize: '12px',
              fontWeight: 500,
              padding: '4px 8px',
              borderRadius: '6px',
              border: '1px solid var(--card-border)',
              '&::before': {
                display: 'none',
              },
            },
          }}
        />
      </Box>
    </GlassCard>
  );
}

export default PitchShiftCard;
